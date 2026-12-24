$ErrorActionPreference='Stop'
$name='soup-test-'+[guid]::NewGuid().ToString('N')
$id=docker run --rm -d --name $name -p 127.0.0.1::5432 -e POSTGRES_HOST_AUTH_METHOD=trust --tmpfs /var/lib/postgresql/data postgres:17-alpine
if($LASTEXITCODE -ne 0){throw 'Docker unavailable'}
try {
 $port=(docker port $id 5432/tcp).Split(':')[-1]
 for($i=0;$i -lt 30;$i++){
  docker exec $id pg_isready -h 127.0.0.1 -U postgres | Out-Null
  if($LASTEXITCODE -eq 0){break}
  Start-Sleep -Milliseconds 500
 }
 $env:SOUP_TEST_DATABASE_URL="postgres://postgres@127.0.0.1:$port/postgres?sslmode=disable"
 go test -count=1 -v ./...
 if($LASTEXITCODE -ne 0){throw 'Tests failed'}
}finally{
 Remove-Item Env:SOUP_TEST_DATABASE_URL -ErrorAction SilentlyContinue
 docker stop $id | Out-Null
}
