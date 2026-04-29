# 启动所有服务的PowerShell脚本

Write-Host "开始启动微服务..." -ForegroundColor Green

# 启动User服务
Write-Host "启动User服务..." -ForegroundColor Cyan
Start-Process -FilePath "go" -ArgumentList "run", "main.go" -WorkingDirectory "d:\demo\user-service" -WindowStyle Minimized
Start-Sleep -Seconds 2

# 启动Stats服务
Write-Host "启动Stats服务..." -ForegroundColor Cyan
Start-Process -FilePath "go" -ArgumentList "run", "main.go" -WorkingDirectory "d:\demo\stats-service" -WindowStyle Minimized
Start-Sleep -Seconds 2

# 启动Cache服务
Write-Host "启动Cache服务..." -ForegroundColor Cyan
Start-Process -FilePath "go" -ArgumentList "run", "main.go" -WorkingDirectory "d:\demo\cache-service" -WindowStyle Minimized
Start-Sleep -Seconds 2

# 启动API Gateway
Write-Host "启动API Gateway..." -ForegroundColor Cyan
Start-Process -FilePath "go" -ArgumentList "run", "main.go" -WorkingDirectory "d:\demo\api-gateway" -WindowStyle Minimized
Start-Sleep -Seconds 2

Write-Host "所有服务启动完成！" -ForegroundColor Green
Write-Host "API Gateway地址: http://localhost:8080" -ForegroundColor Yellow
Write-Host "User服务地址: localhost:8081" -ForegroundColor Yellow
Write-Host "Stats服务地址: localhost:8082" -ForegroundColor Yellow
Write-Host "Cache服务地址: localhost:8083" -ForegroundColor Yellow
