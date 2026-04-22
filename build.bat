@echo off
REM Windows 下无 CGO 构建（使用纯 Go SQLite 驱动）
set CGO_ENABLED=0
set GOOS=windows
set GOARCH=amd64
go build -o monitor-server.exe ./cmd/server
echo done.
