# 학습 데이터(backend\content\base\*.txt)를 서버의 content-base\ 로 올리고, 앱이 떠 있으면 다시 시작해 새 데이터를 읽게 한다.
# 윈도우 기본 ssh·scp 를 쓴다 (Git Bash 필요 없음).
# 사용: .\scripts\upload-data.ps1 deploy@서버주소 /srv/kanji [-Port 22] [-Key $HOME\.ssh\kanji-deploy]
param(
  [Parameter(Mandatory = $true)][string]$Dest,
  [Parameter(Mandatory = $true)][string]$Path,
  [int]$Port = 22,
  [string]$Key = ""
)
$ErrorActionPreference = "Stop"
Set-Location (Join-Path $PSScriptRoot "..")
$files = @(Get-ChildItem "backend\content\base\*.txt")
if ($files.Count -eq 0) { throw "backend\content\base\*.txt 가 없어요" }

$opts = @("-P", "$Port")
$sshOpts = @("-p", "$Port")
if ($Key) { $opts += @("-i", $Key); $sshOpts += @("-i", $Key) }

ssh @sshOpts $Dest "mkdir -p '$Path/content-base'"
if ($LASTEXITCODE -ne 0) { throw "서버 접속 실패" }
scp @opts $files.FullName "${Dest}:$Path/content-base/"
if ($LASTEXITCODE -ne 0) { throw "파일 올리기 실패" }
# 앱이 떠 있으면 다시 시작 (처음 설치 때는 아직 없음)
ssh @sshOpts $Dest "cd '$Path' && if [ -n `"`$(docker compose ps -q --status running app 2>/dev/null)`" ]; then docker compose restart app; fi"
Write-Host "올림: $($files.Count)개 → ${Dest}:$Path/content-base/"
