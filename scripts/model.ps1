param([switch]$Codex)
$ErrorActionPreference='Stop'
Set-Location (Join-Path $PSScriptRoot '..')
if (!(Test-Path data/compose.env)) { throw '请先按 README 部署游戏。' }
$compose=@('compose','--env-file','data/compose.env','-f','compose.yaml')
$lan=docker inspect -f '{{json .NetworkSettings.Ports}}' turtle-soup-game-1 | ConvertFrom-Json | ForEach-Object { $_.'18766/tcp'.HostIp }
if ($LASTEXITCODE) { throw '请先启动 Docker 游戏服务。' }
if ($lan) {
 $env:SOUP_LAN_IP=$lan
 $compose+=@('-f','compose.lan.yaml')
}
$envPath=Join-Path $PWD 'data/compose.env'
$keyPath=Join-Path $PWD 'data/deepseek_key'
$previous=[IO.File]::ReadAllText($envPath)
$utf8=New-Object System.Text.UTF8Encoding($false)
Write-Host '成功切换将重启游戏，当前房间会结束。'
if ($Codex) {
 $root=if($env:CODEX_HOME){$env:CODEX_HOME}else{Join-Path $HOME '.codex'}
 $auth=(Resolve-Path (Join-Path $root 'auth.json')).Path.Replace('\','/')
 $proxy=$env:SOUP_DOCKER_PROXY
 $p=Get-ItemProperty 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Internet Settings'
 if(!$proxy -and $env:SOUP_NO_SYSTEM_PROXY -ne '1' -and $p.ProxyEnable -eq 1 -and $p.ProxyServer -match '^127\.0\.0\.1:(\d+)$'){
  $proxy="http://host.docker.internal:$($Matches[1])"
 }
 $config=@("SOUP_AUTH_PATH='$auth'","SOUP_DOCKER_PROXY='$proxy'")
} else {
 Write-Host '将通过 DeepSeek V4 Flash 进行一次简短的计费测试，不发送游戏内容。'
 $secret=Read-Host '粘贴 DeepSeek API Key 并回车（隐藏输入）' -AsSecureString
 $key=[Net.NetworkCredential]::new('', $secret).Password.Trim()
 if (!$key -or $key -match '\s') {throw '密钥为空或包含空格，未切换。'}
 $candidate=Join-Path $PWD ('data/deepseek_key.'+[guid]::NewGuid().ToString('N'))
 try {
  [IO.File]::WriteAllText($candidate,$key,$utf8)
  $key=$null
  $env:SOUP_AUTH_PATH=$candidate.Replace('\','/')
  $env:SOUP_AUTH_TARGET='/run/secrets/deepseek_key'
  $env:SOUP_BACKEND='deepseek'
  $proxyLine=Get-Content data/compose.env | Where-Object { $_ -match '^SOUP_DOCKER_PROXY=' } | Select-Object -First 1
  docker @compose run --rm -T --no-deps --entrypoint /app/soup game -mode check -backend deepseek
  if ($LASTEXITCODE) {throw '验证失败，原服务未切换。status=0 表示网络连接失败，401 请检查密钥，402 请检查余额，429 请稍后重试。'}
  [IO.File]::Copy($candidate,$keyPath,$true)
 } finally {
  if(Test-Path $candidate){Remove-Item -LiteralPath $candidate}
  Remove-Item Env:SOUP_AUTH_PATH,Env:SOUP_AUTH_TARGET,Env:SOUP_BACKEND,Env:SOUP_DOCKER_PROXY -ErrorAction SilentlyContinue
 }
 $config=@('SOUP_BACKEND=deepseek','SOUP_AUTH_PATH=./data/deepseek_key','SOUP_AUTH_TARGET=/run/secrets/deepseek_key',$proxyLine)
}
[IO.File]::WriteAllLines($envPath,[string[]]$config,$utf8)
docker @compose up -d --wait --no-build --no-deps --force-recreate game
if ($LASTEXITCODE) {
 [IO.File]::WriteAllText($envPath,$previous,$utf8)
 docker @compose up -d --wait --no-build --no-deps game
 throw '启动失败，已恢复原配置，请检查 Docker 服务。'
}
if ($Codex) {Write-Host '已切换到 Codex CLI。'} else {Write-Host '已切换到 DeepSeek V4 Flash，深度思考已关闭。'}
if ($lan){Write-Host "请重新建房 http://$($lan):18766/"}else{Write-Host '请重新建房 http://127.0.0.1:18765/'}
