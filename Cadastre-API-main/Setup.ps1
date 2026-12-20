[CmdletBinding()]
param(
    [switch]$Docker,
    [string]$DbHost = '127.0.0.1',
    [int]$DbPort = 5432,
    [string]$DbUser = 'postgres',
    [string]$DbName = 'cadastre',
    [int]$Port = 8080
)
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
if (Test-Path -LiteralPath '.env') { throw 'Файл .env уже есть. Измените его вручную или сохраните под другим именем.' }
function New-CadastreSecret {
    $bytes = New-Object byte[] 32
    $rng = [Security.Cryptography.RandomNumberGenerator]::Create()
    try { $rng.GetBytes($bytes) } finally { $rng.Dispose() }
    return [BitConverter]::ToString($bytes).Replace('-', '').ToLowerInvariant()
}
$secret = New-CadastreSecret
$composePassword = New-CadastreSecret
if ($Docker) {
    $url = "postgresql://cadastre:${composePassword}@db:5432/cadastre?sslmode=disable"
} else {
    $secure = Read-Host 'Пароль пользователя PostgreSQL' -AsSecureString
    $cred = New-Object System.Management.Automation.PSCredential($DbUser, $secure)
    $pw = [Uri]::EscapeDataString($cred.GetNetworkCredential().Password)
    $login = [Uri]::EscapeDataString($DbUser)
    $db = [Uri]::EscapeDataString($DbName)
    $url = "postgresql://${login}:${pw}@${DbHost}:${DbPort}/${db}?sslmode=disable"
}
$lines = Get-Content -LiteralPath '.env.example' -Encoding UTF8 | ForEach-Object {
    switch -Regex ($_) {
        '^PORT=' { "PORT=$Port" }
        '^JWT_SECRET=' { "JWT_SECRET=$secret" }
        '^POSTGRES_PASSWORD=' { "POSTGRES_PASSWORD=$composePassword" }
        '^DATABASE_URL=' { "DATABASE_URL=$url" }
        default { $_ }
    }
}
[IO.File]::WriteAllLines((Join-Path $PSScriptRoot '.env'), [string[]]$lines, [Text.UTF8Encoding]::new($false))
Write-Host 'Создан локальный .env. Не передавайте его другим людям.'
