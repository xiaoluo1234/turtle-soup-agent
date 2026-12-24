#Requires -Version 7.2
$ErrorActionPreference='Stop'
Push-Location (Join-Path $PSScriptRoot '..')
try {
 npm.cmd ci --prefix web --ignore-scripts --no-audit --no-fund
 if($LASTEXITCODE){throw "安装前端依赖失败"}
 npm.cmd run build --prefix web
 if($LASTEXITCODE){throw "前端构建失败"}
 $deepseek=(Test-Path data/compose.env) -and (Select-String -Quiet -Path data/compose.env -Pattern '^SOUP_BACKEND=deepseek$')
 if(!$deepseek){
 $authRoot=if($env:CODEX_HOME){$env:CODEX_HOME}else{Join-Path $HOME '.codex'}
 $auth=(Resolve-Path (Join-Path $authRoot 'auth.json')).Path.Replace('\','/')
 }
 New-Item -ItemType Directory -Force data/build | Out-Null
 foreach($file in 'data/bridge_token','data/db_password'){
  if(!(Test-Path $file)){
   [Convert]::ToHexString([Security.Cryptography.RandomNumberGenerator]::GetBytes(32)) | Set-Content $file -NoNewline -Encoding ascii
  }
 }
 if(!$deepseek){
 $proxy=$env:SOUP_DOCKER_PROXY
 if(!$proxy -and $IsWindows -and $env:SOUP_NO_SYSTEM_PROXY -ne '1'){
  $p=Get-ItemProperty 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Internet Settings'
  if($p.ProxyEnable -eq 1 -and $p.ProxyServer -match '^127\.0\.0\.1:(\d+)$'){
   $proxy="http://host.docker.internal:$($Matches[1])"
  }
 }
 @("SOUP_AUTH_PATH='$auth'","SOUP_DOCKER_PROXY='$proxy'") | Set-Content data/compose.env -Encoding utf8NoBOM
 }
 $archive='data/build/openai-codex-0.153.4-linux-x64.tgz'
 if(!(Test-Path $archive)){
  npm pack '@openai/codex@0.153.4-linux-x64' --ignore-scripts --silent --pack-destination data/build
  if($LASTEXITCODE){throw 'Codex download failed'}
 }
 $hash=(Get-FileHash $archive -Algorithm SHA512).Hash
 if($hash -ne [Convert]::ToHexString([Convert]::FromBase64String('x1EcwBlY3AObM1VTUHNM2AzAJQsyreGdagpF+qFiYi/Oa30VBktvvG0C6tLtCzqW6hjZNWkGZQWmeVk7MuJKWg=='))){throw 'Codex archive checksum mismatch'}
 tar -xf $archive -C data/build package/vendor/x86_64-unknown-linux-musl/bin/codex
 if($LASTEXITCODE){throw 'Codex extraction failed'}
 $old=@($env:GOOS,$env:GOARCH,$env:CGO_ENABLED)
 try{
  $env:GOOS='linux';$env:GOARCH='amd64';$env:CGO_ENABLED='0'
  go build -trimpath -o data/build/soup ./cmd/server
  if($LASTEXITCODE){throw 'Go build failed'}
 }finally{$env:GOOS,$env:GOARCH,$env:CGO_ENABLED=$old}
 docker compose --env-file data/compose.env up -d --build --wait --wait-timeout 100
 if($LASTEXITCODE){throw 'Docker startup failed'}
}finally{Pop-Location}
