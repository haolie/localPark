set GOOS=linux
set GOARCH=amd64
set CGO_ENABLED=0 
go build -tags debug  -o LocalPark

if %ERRORLEVEL% gtr 0 (
    pause
)