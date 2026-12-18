# Tests install.ps1 and install.cmd the way a user runs them, on Windows
# PowerShell 5.1: one command from the URL, package already downloaded,
# reinstall, uninstall and a package that was tampered with.
#
#   powershell -ExecutionPolicy Bypass -File hack\install-check.ps1 <url> <version>
#
# <url> serves the content of dist/ (a release, or "make release" behind a local
# HTTP server) and must be the address written into install.ps1.
#
# Effect: CHANGES THE LOCAL MACHINE (installs and removes triagem for the current
# user, including the user PATH). Meant for CI, so it only runs with CI set.
# This file stays ASCII, for the same reason as install.ps1.
param([Parameter(Mandatory)][string]$Url, [Parameter(Mandatory)][string]$Version)
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
if (-not $env:CI) { throw 'this test changes the user PATH and the installed triagem; it only runs in CI' }

$Url = $Url.TrimEnd('/')
$dest = Join-Path $env:LOCALAPPDATA 'Programs\triagem'
$package = "triagem_${Version}_windows_amd64"
$tmp = Join-Path ([IO.Path]::GetTempPath()) ('triagem-check-' + [guid]::NewGuid())
New-Item -ItemType Directory $tmp | Out-Null

function Ok($what) { Write-Host "ok    $what" }
function Fail($what, $detail) { Write-Host "FAIL  $what"; if ($detail) { Write-Host $detail }; exit 1 }
function UserPath { @([Environment]::GetEnvironmentVariable('Path', 'User') -split ';' | Where-Object { $_ }) }

# Runs a command line through cmd.exe and returns everything it printed. cmd merges
# stderr: in PowerShell 5.1, 2>&1 on a native command turns stderr into errors.
function Run($line) {
    $out = (& cmd.exe /d /c "$line 2>&1 < nul" | Out-String)
    $script:code = $LASTEXITCODE
    $out
}
# Restricted is the default policy of Windows on a workstation; the CI image is looser.
function RunOneCommand { Run "powershell -NoProfile -ExecutionPolicy Restricted -Command `"irm $Url/install.ps1 | iex`"" }

# Runs both commands by name with the PATH a new terminal would get.
function ExpectVersion($what) {
    $saved = $env:Path
    $env:Path = [Environment]::GetEnvironmentVariable('Path', 'Machine') + ';' + [Environment]::GetEnvironmentVariable('Path', 'User')
    try {
        foreach ($cmd in 'triagem', 'kubectl-triagem') {
            $got = (Run "$cmd version").Trim()
            if ($got -ne $Version) { Fail "${what}: $cmd version is '$got', expected '$Version'" }
        }
    } finally { $env:Path = $saved }
    Ok $what
}

Write-Host "== windows, PowerShell $($PSVersionTable.PSVersion), $Version from $Url"
$before = UserPath
$env:TRIAGEM_LANG = 'en'
$env:TRIAGEM_URL = ''

# A group policy would override the parameter, and the test would prove less than it says.
$policy = (Run 'powershell -NoProfile -ExecutionPolicy Restricted -Command Get-ExecutionPolicy').Trim()
if ($policy -ne 'Restricted') { Fail "the execution policy is '$policy', expected Restricted" }

# 1. One command, with the URL that is written into the installer.
$out = RunOneCommand
if ($code -ne 0) { Fail 'one command' $out }
if ($out -notmatch [regex]::Escape("SHA256 checked: $package.zip")) { Fail 'one command: the SHA256 was not checked' $out }
ExpectVersion 'one command'

# 2. Again, as an update: the PATH entry must not be repeated.
$out = RunOneCommand
if ($code -ne 0) { Fail 'update' $out }
$n = @(UserPath | Where-Object { $_ -eq $dest }).Count
if ($n -ne 1) { Fail "update: $n entries in the user PATH, expected 1" }
ExpectVersion 'update'

# 3. Uninstall, with install.cmd from the package. Its exit code is the one of
#    "pause", so the checks look at the result.
Invoke-WebRequest "$Url/$package.zip" -OutFile "$tmp\$package.zip" -UseBasicParsing
Expand-Archive "$tmp\$package.zip" -DestinationPath $tmp
$folder = Join-Path $tmp $package
$out = Run "$folder\install.cmd -Uninstall"
if (Test-Path $dest) { Fail 'uninstall left files behind' $out }
if ((UserPath) -join ';' -ne ($before -join ';')) { Fail 'uninstall: the user PATH is not what it was' ((UserPath) -join ';') }
Ok 'uninstall'

# 4. Package already downloaded, in Portuguese, with the "downloaded from the
#    internet" mark that Explorer leaves. The invalid URL proves nothing is downloaded.
Get-ChildItem $folder | ForEach-Object { Set-Content -Path $_.FullName -Stream Zone.Identifier -Value "[ZoneTransfer]`r`nZoneId=3" }
$env:TRIAGEM_LANG = 'pt-BR'
$env:TRIAGEM_URL = 'http://127.0.0.1:1'
$out = Run "$folder\install.cmd"
if ($out -notmatch 'instalando a partir do pacote') { Fail 'package: did not install from the folder, or not in Portuguese' $out }
$marked = @(Get-ChildItem $dest -Filter *.exe | Where-Object { Get-Item $_.FullName -Stream Zone.Identifier -ErrorAction SilentlyContinue })
if ($marked) { Fail "package: the mark is still on $($marked.Name -join ', ')" $out }
ExpectVersion 'package'
$env:TRIAGEM_LANG = 'en'
Run "$folder\install.cmd -Uninstall" | Out-Null

# 5. A package that does not match SHA256SUMS must be refused.
$bad = Join-Path $tmp 'bad'
New-Item -ItemType Directory $bad | Out-Null
Invoke-WebRequest "$Url/SHA256SUMS" -OutFile "$bad\SHA256SUMS" -UseBasicParsing
Invoke-WebRequest "$Url/install.ps1" -OutFile "$tmp\install.ps1" -UseBasicParsing
Copy-Item "$tmp\$package.zip" $bad
Add-Content "$bad\$package.zip" 'tampered'
$env:TRIAGEM_URL = ([uri]$bad).AbsoluteUri
$out = Run "powershell -NoProfile -ExecutionPolicy Bypass -File $tmp\install.ps1"
if ($code -eq 0) { Fail 'tampered package was installed' $out }
if ($out -notmatch 'SHA256 does not match') { Fail 'tampered package: refused for another reason' $out }
if (Test-Path $dest) { Fail 'tampered package: something was written' $out }
Ok 'tampered package refused'

Remove-Item -Recurse -Force $tmp
exit 0
