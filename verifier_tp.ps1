param([ValidateSet('debut','fin')][string]$Phase = 'debut', [string]$BaseUrl = 'http://127.0.0.1:8081')
$ErrorActionPreference='Stop'
function Check([string]$Uri,[string]$Method,[int]$Expected,[string]$Payload='') {
  $actual=0; $response=$null
  try {
    if ($Payload -eq '') {
      $response=Invoke-WebRequest -UseBasicParsing -Uri $Uri -Method $Method -TimeoutSec 15
    } else {
      $response=Invoke-WebRequest -UseBasicParsing -Uri $Uri -Method $Method -ContentType 'application/json' -Body ([Text.Encoding]::UTF8.GetBytes($Payload)) -TimeoutSec 15
    }
    $actual=[int]$response.StatusCode
  } catch {
    if ($_.Exception.Response) { $actual=[int]$_.Exception.Response.StatusCode } else { throw }
  }
  if ($actual -ne $Expected) { throw "$Method $Uri : HTTP $actual (attendu $Expected)" }
  Write-Host "OK HTTP $Expected - $Method $Uri"
  return $response
}
$null=Check "$BaseUrl/healthz" GET 200
$null=Check "$BaseUrl/readyz" GET 200
if ($Phase -eq 'debut') {
  $null=Check "$BaseUrl/api/expenses" GET 501
  $null=Check "$BaseUrl/api/expenses" POST 501 '{"description":"Cafe","amount_cents":850,"author":"Equipe A"}'
} else {
  $null=Check "$BaseUrl/api/expenses" GET 200
  $valid=@{description='Cafe atelier';amount_cents=850;author='Equipe A'} | ConvertTo-Json -Compress
  $r=Check "$BaseUrl/api/expenses" POST 201 $valid
  $obj=$r.Content | ConvertFrom-Json
  if ($obj.id -le 0) { throw 'Id SQL manquant' }
  $r=Check "$BaseUrl/api/expenses" GET 200
  $items = ($r.Content | ConvertFrom-Json).expenses
  $matches = @($items | Where-Object { $_.id -eq $obj.id })
  if ($matches.Count -lt 1) { throw 'GET : depense non visible' }
  $bad=@{description='Cafe';amount_cents=-5;author='Equipe A'} | ConvertTo-Json -Compress
  $null=Check "$BaseUrl/api/expenses" POST 400 $bad
}
Write-Host "PASS : verification phase $Phase" -ForegroundColor Green
