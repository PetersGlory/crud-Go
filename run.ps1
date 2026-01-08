# run.ps1
$env:DB_HOST="localhost"
$env:DB_PORT="5432"
$env:DB_USER="postgres"
$env:DB_PASSWORD="12@Peter"  # Change to your actual password
$env:DB_NAME="crud_db"
$env:JWT_SECRET="my-secret-jwt-key"
$env:PORT="8080"

go run main.go