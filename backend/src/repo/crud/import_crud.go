package crud

import (
	"time"

	"openfm/src/core"
	"openfm/src/repo/models"
)

const importColumns = `id, user_id, kind, status, coalesce(lastfm_user, ''), coalesce(api_key, ''), coalesce(api_url, ''), coalesce(file_name, ''), target, from_ts, to_ts,
	page, total_pages, total, imported, skipped, coalesce(error, ''), created_at, updated_at, finished_at`

func scanImport(row scanner) (models.ImportJob, error) {
	var j models.ImportJob
	err := row.Scan(&j.Id, &j.UserId, &j.Kind, &j.Status, &j.LastfmUser, &j.ApiKey, &j.ApiUrl, &j.FileName, &j.Target, &j.FromTs, &j.ToTs,
		&j.Page, &j.TotalPages, &j.Total, &j.Imported, &j.Skipped, &j.Error, &j.CreatedAt, &j.UpdatedAt, &j.FinishedAt)
	return j, err
}

func CreateImportJob(q core.Querier, job models.ImportJob) (models.ImportJob, error) {
	return scanImport(q.QueryRow(
		`insert into import_job (user_id, kind, status, lastfm_user, api_key, api_url, file_name, from_ts, to_ts, total, imported, skipped, error, finished_at, target)
		 values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15) returning `+importColumns,
		job.UserId, job.Kind, job.Status, nullableString(job.LastfmUser), nullableString(job.ApiKey), nullableString(job.ApiUrl),
		nullableString(job.FileName), job.FromTs, job.ToTs,
		job.Total, job.Imported, job.Skipped, nullableString(job.Error), job.FinishedAt, target(job.Target),
	))
}

func GetImportJobs(q core.Querier, userId int, limit int) ([]models.ImportJob, error) {
	rows, err := q.Query(`select `+importColumns+` from import_job where user_id=$1 order by id desc limit $2`, userId, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	jobs := make([]models.ImportJob, 0)
	for rows.Next() {
		job, err := scanImport(rows)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}

	return jobs, rows.Err()
}

func GetImportJob(q core.Querier, id int) (models.ImportJob, error) {
	return scanImport(q.QueryRow(`select `+importColumns+` from import_job where id=$1`, id))
}

func HasActiveImport(q core.Querier, userId int) (bool, error) {
	var exists bool
	err := q.QueryRow(
		`select exists(select 1 from import_job where user_id=$1 and status in ('pending', 'running'))`, userId,
	).Scan(&exists)
	return exists, err
}

// TakeImportJob gives the next job to the worker. Jobs left "running" by a
// stopped service are continued from the saved page.
func TakeImportJob(q core.Querier, now time.Time) (models.ImportJob, error) {
	return scanImport(q.QueryRow(
		`update import_job set status='running', updated_at=$1
		 where id = (
		     select id from import_job
		     where kind = 'lastfm' and (status = 'pending' or (status = 'running' and updated_at < $1::timestamp - interval '2 minutes'))
		     order by id limit 1 for update skip locked
		 )
		 returning `+importColumns,
		now.UTC(),
	))
}

// SaveImportProgress stores the progress; false means the job was canceled.
func SaveImportProgress(q core.Querier, job models.ImportJob, now time.Time) (bool, error) {
	result, err := q.Exec(
		`update import_job set page=$2, total_pages=$3, total=$4, imported=$5, skipped=$6, to_ts=$7, updated_at=$8
		 where id=$1 and status='running'`,
		job.Id, job.Page, job.TotalPages, job.Total, job.Imported, job.Skipped, job.ToTs, now.UTC(),
	)
	if err != nil {
		return false, err
	}

	affected, err := result.RowsAffected()
	return affected > 0, err
}

func FinishImportJob(q core.Querier, id int, status string, message string, now time.Time) error {
	_, err := q.Exec(
		`update import_job set status=$2, error=$3, updated_at=$4, finished_at=$4, api_key=null
		 where id=$1 and status in ('pending', 'running')`,
		id, status, nullableString(message), now.UTC(),
	)
	return err
}

// ReleaseImportJob returns a job to the queue (the service is stopping).
func ReleaseImportJob(q core.Querier, id int, now time.Time) error {
	_, err := q.Exec(`update import_job set status='pending', updated_at=$2 where id=$1 and status='running'`, id, now.UTC())
	return err
}

// FailInterruptedFileImports: the data of a file import lives in the memory,
// it is lost when the service is restarted.
func FailInterruptedFileImports(q core.Querier, now time.Time) error {
	_, err := q.Exec(
		`update import_job set status='failed', error='Interrupted by the restart of the service, upload the file again',
		     finished_at=$1, updated_at=$1
		 where kind='file' and status in ('pending', 'running')`,
		now.UTC(),
	)
	return err
}

func CancelImportJob(q core.Querier, id int, userId int, now time.Time) (bool, error) {
	result, err := q.Exec(
		`update import_job set status='canceled', finished_at=$3, updated_at=$3, api_key=null
		 where id=$1 and user_id=$2 and status in ('pending', 'running')`,
		id, userId, now.UTC(),
	)
	if err != nil {
		return false, err
	}

	affected, err := result.RowsAffected()
	return affected > 0, err
}

func target(value string) string {
	if value == models.ImportLoved {
		return value
	}

	return models.ImportScrobbles
}
