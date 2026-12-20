<#
.SYNOPSIS
    绫音交流论坛 - 一键启动脚本
.DESCRIPTION
    自动检查环境依赖（MySQL / Redis / Go / Node），启动后端和前端，并打开浏览器。
#>

$ErrorActionPreference = 'Continue'
$ProjectRoot = $PSScriptRoot
if (-not $ProjectRoot) { $ProjectRoot = Split-Path -Parent $MyInvocation.MyCommand.Path }

function Write-Step($msg) { Write-Host "`n>>> $msg" -ForegroundColor Cyan }
function Write-Ok($msg)   { Write-Host "    [OK] $msg" -ForegroundColor Green }
function Write-Warn($msg) { Write-Host "    [!]  $msg" -ForegroundColor Yellow }
function Write-Err($msg)  { Write-Host "    [X]  $msg" -ForegroundColor Red }

function Pause-Exit {
    param([int]$Code = 0)
    Write-Host "`n按回车键退出..." -ForegroundColor Gray
    [void](Read-Host)
    exit $Code
}

function Test-Port($port) {
    try {
        $tcp = New-Object System.Net.Sockets.TcpClient
        $tcp.Connect('127.0.0.1', $port)
        $tcp.Close()
        return $true
    } catch { return $false }
}

# 自动从 phpStudy 启动 MySQL（如未运行）
function Start-MySQL {
    $mysqld = $null
    $myini = $null
    if (Test-Path 'D:\phpstudy_pro\Extensions\MySQL5.7.26\bin\mysqld.exe') {
        $mysqld = 'D:\phpstudy_pro\Extensions\MySQL5.7.26\bin\mysqld.exe'
        $myini  = 'D:\phpstudy_pro\Extensions\MySQL5.7.26\my.ini'
    } elseif (Test-Path 'D:\phpstudy_pro\Extensions\MySQL8.0.12\bin\mysqld.exe') {
        $mysqld = 'D:\phpstudy_pro\Extensions\MySQL8.0.12\bin\mysqld.exe'
        $myini  = 'D:\phpstudy_pro\Extensions\MySQL8.0.12\my.ini'
    }
    if (-not $mysqld) { return $false }
    Start-Process -FilePath $mysqld -ArgumentList "--defaults-file=`"$myini`"", '--console', '--log_syslog=0' -WindowStyle Hidden
    # 等待 3306 就绪
    $w = 0
    while (-not (Test-Port 3306) -and $w -lt 30) { Start-Sleep -Milliseconds 500; $w++ }
    return (Test-Port 3306)
}

# 自动从 phpStudy 启动 Redis（如未运行）
function Start-Redis {
    $redis = $null
    if (Test-Path 'D:\phpstudy_pro\Extensions\redis3.0.504\redis-server.exe') {
        $redis = 'D:\phpstudy_pro\Extensions\redis3.0.504\redis-server.exe'
    }
    if (-not $redis) { return $false }
    Start-Process -FilePath $redis -ArgumentList '--port','6379' -WindowStyle Hidden
    $w = 0
    while (-not (Test-Port 6379) -and $w -lt 20) { Start-Sleep -Milliseconds 500; $w++ }
    return (Test-Port 6379)
}

try {
    Write-Host "========================================" -ForegroundColor Cyan
    Write-Host "  绫音交流论坛 - 一键启动" -ForegroundColor Cyan
    Write-Host "========================================" -ForegroundColor Cyan

    # ---------- 环境检查 ----------
    Write-Step '检查环境依赖...'

    # MySQL
    if (Test-Port 3306) {
        Write-Ok "MySQL 已在 3306 端口运行"
    } else {
        Write-Warn 'MySQL 未运行，尝试从 phpStudy 启动...'
        if (Start-MySQL) {
            Write-Ok "MySQL 已自动启动 (3306)"
        } else {
            Write-Err 'MySQL 自动启动失败！请手动启动 phpStudy 中的 MySQL'
            Write-Host "    DSN 见 config.yaml" -ForegroundColor Gray
            Pause-Exit 1
        }
    }

    # Redis
    if (Test-Port 6379) {
        Write-Ok "Redis 已在 6379 端口运行"
    } else {
        Write-Warn 'Redis 未运行，尝试从 phpStudy 启动...'
        if (Start-Redis) {
            Write-Ok "Redis 已自动启动 (6379)"
        } else {
            Write-Warn 'Redis 是必需依赖，后端将无法启动'
            Write-Host "    建议: D:\phpstudy_pro\Extensions\redis3.0.504\redis-server.exe" -ForegroundColor Gray
        }
    }

    # 修复 Redis RDB 快照写盘失败导致拒绝写入的问题（phpStudy Redis 常见）
    if (Test-Port 6379) {
        $redisCli = $null
        $rc = Get-Command redis-cli -ErrorAction SilentlyContinue
        if ($rc) { $redisCli = $rc.Source }
        elseif (Test-Path 'D:\phpstudy_pro\Extensions\redis3.0.504\redis-cli.exe') { $redisCli = 'D:\phpstudy_pro\Extensions\redis3.0.504\redis-cli.exe' }
        if ($redisCli) {
            try { & $redisCli CONFIG SET stop-writes-on-bgsave-error no 2>&1 | Out-Null; Write-Ok "Redis RDB 写盘保护已关闭" } catch {}
        }
    }

    # Go
    $goExe = $null
    $goCmd = Get-Command go -ErrorAction SilentlyContinue
    if ($goCmd) {
        $goExe = $goCmd.Source
    } elseif (Test-Path 'D:\GO语言\bin\go.exe') {
        $goExe = 'D:\GO语言\bin\go.exe'
        $env:Path = "D:\GO语言\bin;$env:Path"
    }
    if ($goExe) {
        Write-Ok "Go: $goExe"
    } else {
        Write-Err '未找到 Go 编译器，请安装或加入 PATH'
        Pause-Exit 1
    }

    # Node/npm
    $npmExe = $null
    $npmCmd = Get-Command npm.cmd -ErrorAction SilentlyContinue
    if (-not $npmCmd) { $npmCmd = Get-Command npm -ErrorAction SilentlyContinue }
    if ($npmCmd) {
        $npmExe = $npmCmd.Source
    } elseif (Test-Path 'C:\Program Files\nodejs\npm.cmd') {
        $npmExe = 'C:\Program Files\nodejs\npm.cmd'
    }
    if ($npmExe) {
        Write-Ok "npm: $npmExe"
    } else {
        Write-Err '未找到 npm，请安装 Node.js'
        Pause-Exit 1
    }

    # ---------- 端口占用检查 ----------
    Write-Step '检查端口占用...'

    $backendRunning  = Test-Port 10086
    $frontendRunning = Test-Port 1171

    if ($backendRunning) {
        Write-Warn '10086 端口已占用（后端可能已运行）— 复用现有进程'
    } else {
        Write-Ok '10086 端口空闲'
    }
    if ($frontendRunning) {
        Write-Warn '1171 端口已占用（前端可能已运行）— 复用现有进程'
    } else {
        Write-Ok '1171 端口空闲'
    }

    # ---------- 启动后端 ----------
    if (-not $backendRunning) {
        Write-Step '启动后端 (go run cmd/forum)...'
        $beCmd = "Set-Location '$ProjectRoot'; `$env:Path = 'D:\GO语言\bin;' + `$env:Path; `$env:GOPROXY = 'https://goproxy.cn,direct'; `$env:GOSUMDB = 'off'; go run .\cmd\forum\; Write-Host '按回车关闭此窗口...' -ForegroundColor Yellow; [void](Read-Host)"
        $backendProc = Start-Process powershell -ArgumentList "-NoExit", "-Command", $beCmd -WindowStyle Normal -PassThru
        Write-Ok "后端窗口已启动 (PID=$($backendProc.Id))"

        $waited = 0
        while (-not (Test-Port 10086) -and $waited -lt 90) {
            Start-Sleep -Seconds 1
            $waited++
        }
        if (Test-Port 10086) {
            Write-Ok "后端就绪 (等待 ${waited}s) -> http://localhost:10086"
        } else {
            Write-Err '后端启动超时（90s），请查看后端窗口报错'
            Pause-Exit 1
        }
    } else {
        Write-Ok '后端已在运行，跳过'
    }

    # ---------- 启动前端 ----------
    if (-not $frontendRunning) {
        Write-Step '启动前端 (npm run dev)...'
        $feCmd = "Set-Location '$ProjectRoot\web'; npm.cmd run dev; Write-Host '按回车关闭此窗口...' -ForegroundColor Yellow; [void](Read-Host)"
        $frontendProc = Start-Process powershell -ArgumentList "-NoExit", "-Command", $feCmd -WindowStyle Normal -PassThru
        Write-Ok "前端窗口已启动 (PID=$($frontendProc.Id))"

        $waited = 0
        while (-not (Test-Port 1171) -and $waited -lt 30) {
            Start-Sleep -Seconds 1
            $waited++
        }
        if (Test-Port 1171) {
            Write-Ok "前端就绪 (等待 ${waited}s) -> http://localhost:1171"
        } else {
            Write-Err '前端启动超时，请查看前端窗口报错'
            Pause-Exit 1
        }
    } else {
        Write-Ok '前端已在运行，跳过'
    }

    # ---------- 打开浏览器 ----------
    Write-Step '打开浏览器...'
    Start-Sleep -Seconds 1
    Start-Process 'http://localhost:1171'
    Write-Ok '已打开 http://localhost:1171'

    # ---------- 完成 ----------
    Write-Host "`n========================================" -ForegroundColor Green
    Write-Host "  启动完成！" -ForegroundColor Green
    Write-Host "========================================" -ForegroundColor Green
    Write-Host "  前端:    http://localhost:1171" -ForegroundColor White
    Write-Host "  后端:    http://localhost:10086" -ForegroundColor White
    Write-Host "  健康检查: http://localhost:10086/health" -ForegroundColor White
    Write-Host "`n  默认账号:" -ForegroundColor White
    Write-Host "    admin   / admin123   (管理员)" -ForegroundColor White
    Write-Host "    tester  / tester123  (普通用户)" -ForegroundColor White
    Write-Host "`n  关闭服务: 运行 stop.ps1 或关闭弹出的两个窗口" -ForegroundColor Gray
    Write-Host "========================================`n" -ForegroundColor Green

    Pause-Exit 0

} catch {
    Write-Err "发生异常: $($_.Exception.Message)"
    Pause-Exit 1
}
