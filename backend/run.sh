#!/bin/bash
# Local run with live reload. Settings are read from backend/.env (see .env.example).
cd "$(dirname "$0")"
go run github.com/air-verse/air@v1.61.5
