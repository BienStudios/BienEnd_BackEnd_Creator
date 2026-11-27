Write-Host "Compilando nueva imagen Docker..." -ForegroundColor Cyan
docker build --load -t bienend_backend_creator .

if ($LASTEXITCODE -eq 0) {
    Write-Host "Lanzando contenedor TUI..." -ForegroundColor Green
    docker run --rm -it bienend_backend_creator
} else {
    Write-Host "Error en el build del contenedor" -ForegroundColor Red
}
