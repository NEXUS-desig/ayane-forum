<#
.SYNOPSIS
    绫音交流论坛 - 一键停止脚本
.DESCRIPTION
    关闭后端 (go run) 和前端 (vite dev) 进程，释放 10086/1171 端口。
#>

$ErrorActionPreference = 'Continue'

function Write-Ok($msg)   { Write-Host "    [OK] $msg" -ForegroundColor Green }
function Write-Warn($msg) { Write-Host "    [!]  $msg" -ForegroundColor Yellow }

function Stop-ByPort($port) {
    try {
        $conns = Get-NetTCPConnection -LocalPort $port -State Listen -ErrorAction SilentlyContinue
        if (-not $conns) {
            Write-Warn "端口 $port 无监听进程"
            return
        }
        foreach ($conn in $conns) {
            $proc = Get-Process -Id $conn.OwningProcess -ErrorAction SilentlyContinue
            if ($proc) {
                $procName = $proc.Name
                $procId = $proc.Id
                Stop-Process -Id $procId -Force -ErrorAction SilentlyContinue
                Write-Ok "已停止端口 ${port}: $procName (PID=$procId)"
            }
        }
    } catch {
        Write-Warn "停止端口 $port 时出错: $($_.Exception.Message)"
    }
}

Write-Host "`n>>> 停止论坛服务..." -ForegroundColor Cyan

# 后端：10086 端口监听进程
Stop-ByPort 10086

# 前端：1171 端口监听进程
Stop-ByPort 1171

# 兜底：按进程名匹配 forum.exe（go run 编译产物）
try {
    $forumProcs = Get-Process -Name 'forum' -ErrorAction SilentlyContinue
    if ($forumProcs) {
        foreach ($p in $forumProcs) {
            Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue
            Write-Ok "已停止 forum.exe (PID=$($p.Id))"
        }
    }
} catch {
    # 忽略
}

Write-Host "`n>>> 完成。`n" -ForegroundColor Green

Write-Host "按回车键退出..." -ForegroundColor Gray
[void](Read-Host)
