# Lance le jeu. Appelé par Jouer.cmd.
param([switch]$SansFenetre, [string]$Donnees = '', [int]$Port = 8794)
$OutputEncoding = [Console]::OutputEncoding = [Text.Encoding]::UTF8
$env:WSL_UTF8 = '1'
$racine = Split-Path $PSScriptRoot
function Stop-Avec($m) { Write-Host ''; Write-Host $m -ForegroundColor Yellow; exit 1 }
function Test-Adresse($u) { try { (Invoke-WebRequest $u -UseBasicParsing -TimeoutSec 3).StatusCode -eq 200 } catch { $false } }
function Open-Fenetre($u) {
  if ($SansFenetre) { Write-Host "Address: $u"; return }
  foreach ($n in "${env:ProgramFiles(x86)}\Microsoft\Edge\Application\msedge.exe", "$env:ProgramFiles\Microsoft\Edge\Application\msedge.exe", "$env:ProgramFiles\Google\Chrome\Application\chrome.exe") {
    if (Test-Path $n) { Start-Process $n "--app=$u", '--start-maximized'; return }
  }
  Start-Process $u
}
Write-Host 'Vigilance orange is getting ready (a few seconds if WSL was asleep)...'
if (-not (Get-Command wsl.exe -ErrorAction SilentlyContinue)) { Stop-Avec "WSL is not installed on this PC: the game needs it to run the real Terraform." }
if (-not (Test-Path "$racine\bin\vigilance")) { Stop-Avec "The game program is missing (bin\vigilance). Build it with: sh outils/construire.sh" }
$ou = wsl.exe -e bash -lc 'command -v terraform'
if ($LASTEXITCODE -ne 0 -or -not $ou) { Stop-Avec "Terraform was not found in WSL. Check with: wsl terraform version" }
$dos = if ($Donnees) { $Donnees } else { (wsl.exe -e sh -c 'echo $HOME').Trim() + '/.local/share/vigilance-orange' }

# Déjà ouvert ? On rouvre seulement la fenêtre.
$a = wsl.exe -e cat "$dos/adresse.txt" 2>$null
if ($a -and (Test-Adresse $a)) { Write-Host 'The game was already running.'; Open-Fenetre $a; exit 0 }

$lecteur = $racine.Substring(0, 1).ToLower()
$chemin = "/mnt/$lecteur" + $racine.Substring(2).Replace('\', '/')
$ouvert = $false
$opts = @('-port', $Port, '-donnees', $dos, '-veille', '90')
wsl.exe -e "$chemin/bin/vigilance" @opts | ForEach-Object {
  if ($_ -match '^PRET (\S+)') {
    $u = $Matches[1]
    for ($i = 0; $i -lt 40 -and -not (Test-Adresse $u); $i++) { Start-Sleep -Milliseconds 250 }
    Open-Fenetre $u; $ouvert = $true
    Write-Host ''
    Write-Host 'The game is open. Keep this black window minimized in a corner:'
    Write-Host 'it closes by itself a minute and a half after you close the game.'
  } else { Write-Host $_ }
}
if (-not $ouvert) { Stop-Avec "The game did not start. The message above says why." }
exit 0
