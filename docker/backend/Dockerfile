FROM golang:1.23-alpine AS build

WORKDIR /src
COPY ./backend/go.mod ./backend/go.sum ./
RUN go mod download

COPY ./backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/openfm ./src

# ---- PROD build ----
# One binary serves the api, the scrobbler protocols and runs the import.
FROM alpine:3.20 AS prod

RUN apk add --no-cache ca-certificates tzdata
COPY --from=build /out/openfm /usr/local/bin/openfm

EXPOSE 8800
CMD ["openfm"]
