# CentOS Stream 10 构建脚本 (PowerShell)
# 用于在 Windows 上交叉编译

Write-Host "==========================================" -ForegroundColor Cyan
Write-Host "CentOS Stream 10 构建脚本" -ForegroundColor Cyan
Write-Host "==========================================" -ForegroundColor Cyan

# 检查 Go 是否安装
try {
    $goVersion = go version
    Write-Host "检测到 Go: $goVersion" -ForegroundColor Green
}
catch {
    Write-Host "错误: 未找到 Go 编译器，请先安装 Go 1.24+" -ForegroundColor Red
    exit 1
}

# 设置构建参数
$buildType = if ($args[0]) { $args[0] } else { "static" }
$outputName = "node-centos10"

if ($buildType -eq "static") {
    Write-Host "使用静态链接构建..." -ForegroundColor Yellow
    $env:CGO_ENABLED = "0"
    $env:GOOS = "linux"
    $env:GOARCH = "amd64"
    
    go build `
        -a `
        -installsuffix cgo `
        -ldflags '-extldflags "-static"' `
        -o $outputName `
        main.go
    
}
elseif ($buildType -eq "dynamic") {
    Write-Host "使用动态链接构建..." -ForegroundColor Yellow
    $env:GOOS = "linux"
    $env:GOARCH = "amd64"
    
    go build `
        -o "$outputName-dynamic" `
        main.go
    
    $outputName = "$outputName-dynamic"
}
else {
    Write-Host "错误: 未知的构建类型: $buildType" -ForegroundColor Red
    Write-Host "用法: .\build-centos10.ps1 [static|dynamic]"
    exit 1
}

# 检查构建结果
if (Test-Path $outputName) {
    $fileInfo = Get-Item $outputName
    $fileSize = "{0:N2} MB" -f ($fileInfo.Length / 1MB)
    
    Write-Host "==========================================" -ForegroundColor Green
    Write-Host "构建成功！" -ForegroundColor Green
    Write-Host "输出文件: $outputName" -ForegroundColor Green
    Write-Host "文件大小: $fileSize" -ForegroundColor Green
    Write-Host "==========================================" -ForegroundColor Green
    
    Write-Host ""
    Write-Host "文件信息:" -ForegroundColor Cyan
    Write-Host "  路径: $($fileInfo.FullName)"
    Write-Host "  大小: $fileSize"
    Write-Host "  修改时间: $($fileInfo.LastWriteTime)"
    Write-Host ""
}
else {
    Write-Host "错误: 构建失败，未找到输出文件" -ForegroundColor Red
    exit 1
}

