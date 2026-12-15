# Instalador da triagem para Windows. Sem administrador.
#
# Dois jeitos de usar:
#   1. pacote baixado: extraia o .zip e de dois cliques em install.cmd
#   2. direto da URL:  $env:TRIAGEM_URL='<url>'; irm <url>/install.ps1 | iex
#      (baixa o pacote e confere o SHA256 antes de instalar)
#
# Efeito: ALTERA A MAQUINA LOCAL. Copia triagem.exe e kubectl-triagem.exe para
# %LOCALAPPDATA%\Programs\triagem, remove a marca de "baixado da internet"
# (SmartScreen) e acrescenta a pasta ao PATH do usuario.
# Remover: install.cmd -Uninstall   (ou install.ps1 -Uninstall)
param([switch]$Uninstall)
$ErrorActionPreference = 'Stop'

$destino = if ($env:TRIAGEM_DESTINO) { $env:TRIAGEM_DESTINO } else { Join-Path $env:LOCALAPPDATA 'Programs\triagem' }
$url = if ($env:TRIAGEM_URL) { $env:TRIAGEM_URL } else { '@URL_DISTRIBUICAO@' }
if ($url -like '@*@') { $url = '' }

function Get-PathUsuario { [Environment]::GetEnvironmentVariable('Path', 'User') }
function Set-PathUsuario($v) { [Environment]::SetEnvironmentVariable('Path', $v, 'User') }

if ($Uninstall) {
    if (Test-Path $destino) { Remove-Item -Recurse -Force $destino }
    $p = (Get-PathUsuario) -split ';' | Where-Object { $_ -and $_ -ne $destino }
    Set-PathUsuario ($p -join ';')
    Write-Host "triagem removida de $destino e do PATH do usuario."
    return
}

$tmp = Join-Path ([IO.Path]::GetTempPath()) ("triagem-" + [guid]::NewGuid())
New-Item -ItemType Directory -Force $tmp | Out-Null
try {
    $aqui = if ($PSScriptRoot) { $PSScriptRoot } else { '' }
    if ($aqui -and (Test-Path (Join-Path $aqui 'triagem.exe'))) {
        $origem = Join-Path $aqui 'triagem.exe'
        Write-Host "instalando a partir do pacote em $aqui"
    } elseif ($url) {
        Write-Host "baixando de $url"
        $ProgressPreference = 'SilentlyContinue'
        Invoke-WebRequest "$url/SHA256SUMS" -OutFile "$tmp\SHA256SUMS" -UseBasicParsing
        $linha = Get-Content "$tmp\SHA256SUMS" | Where-Object { $_ -match '_windows_amd64\.zip$' } | Select-Object -Last 1
        if (-not $linha) { throw "nao ha pacote windows_amd64 em $url" }
        $esperado, $arquivo = $linha -split '\s+', 2
        Invoke-WebRequest "$url/$arquivo" -OutFile "$tmp\$arquivo" -UseBasicParsing
        $obtido = (Get-FileHash "$tmp\$arquivo" -Algorithm SHA256).Hash
        if ($obtido -ne $esperado) { throw "SHA256 nao confere para $arquivo; nada foi instalado" }
        Write-Host "SHA256 conferido: $arquivo"
        Expand-Archive "$tmp\$arquivo" -DestinationPath "$tmp\pacote" -Force
        $origem = Join-Path "$tmp\pacote" (Join-Path ($arquivo -replace '\.zip$', '') 'triagem.exe')
        if (-not (Test-Path $origem)) { throw "pacote $arquivo sem o binario esperado" }
    } else {
        throw "nao achei triagem.exe ao lado do instalador nem TRIAGEM_URL. Extraia o .zip e rode install.cmd de dentro da pasta extraida."
    }

    New-Item -ItemType Directory -Force $destino | Out-Null
    Copy-Item $origem (Join-Path $destino 'triagem.exe') -Force
    Copy-Item $origem (Join-Path $destino 'kubectl-triagem.exe') -Force
    # Binario nao assinado: sem isso o SmartScreen bloqueia a primeira execucao.
    # O SHA256 (modo URL) ja foi conferido; vale so para os .exe desta pasta.
    if (Get-Command Unblock-File -ErrorAction SilentlyContinue) {
        Get-ChildItem $destino -Filter *.exe | Unblock-File
        Write-Host "Windows: removi a marca de 'baixado da internet' so dos .exe em $destino (binario nao assinado)"
    }

    $versao = & (Join-Path $destino 'triagem.exe') version
    Write-Host "triagem $versao instalada em $destino (tambem como: kubectl triagem)"

    $p = (Get-PathUsuario) -split ';' | Where-Object { $_ }
    if ($p -notcontains $destino) {
        Set-PathUsuario ((@($p) + $destino) -join ';')
        Write-Host "PATH do usuario: acrescentei $destino"
    }
    if (($env:Path -split ';') -notcontains $destino) { $env:Path = "$env:Path;$destino" }

    Write-Host ""
    Write-Host "Abra um terminal novo e rode:"
    Write-Host "  triagem doctor --context <cluster>     # confere acesso, nao altera nada"
} finally {
    Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}
