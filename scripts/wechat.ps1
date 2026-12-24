#Requires -Version 7.2
param([string]$Room,[switch]$Check,[switch]$Probe,[switch]$Direct)
$ErrorActionPreference='Stop'
Push-Location (Join-Path $PSScriptRoot '..')
$oldToken=$env:SOUP_TOKEN
$oldRoom=$env:SOUP_ROOM
try{
 if(!(Test-Path bridge/node_modules/wechaty)){
  npm ci --prefix bridge --ignore-scripts --no-audit --no-fund
  if($LASTEXITCODE){throw '安装微信桥接依赖失败'}
 }
 Invoke-WebRequest http://127.0.0.1:18765/healthz -TimeoutSec 5 | Out-Null
 $env:SOUP_TOKEN=(Get-Content data/bridge_token -Raw).Trim()
 $headers=@{Authorization="Bearer $env:SOUP_TOKEN"}
 Invoke-RestMethod http://127.0.0.1:18765/message -Method Post -Headers $headers -ContentType 'application/json' -Body '{"Mentioned":false}' -TimeoutSec 5 | Out-Null
 $options=@()
 if($Direct){$options+="--direct"}
 if($Check){node bridge/bot.mjs --check}
 elseif($Probe){node bridge/bot.mjs --probe @options}
 else{
  if(!$Room){$Room=Read-Host '请输入唯一的微信测试群名'}
  if([string]::IsNullOrWhiteSpace($Room)){throw '群名不能为空'}
  $env:SOUP_ROOM=$Room.Trim()
  node bridge/bot.mjs @options
 }
 if($LASTEXITCODE){throw '微信桥接启动失败'}
}finally{
 $env:SOUP_TOKEN=$oldToken
 $env:SOUP_ROOM=$oldRoom
 Pop-Location
}
