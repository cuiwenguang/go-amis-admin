param(
    [string]$SessionId = "unknown-session",
    [string]$TargetBranch = "main",
    [string]$SourceBranch = $null
)

# 1. 检查环境变量
if (-not $env:GH_TOKEN) {
    Write-Host "❌ Error: Please set `$env:GH_TOKEN` first."
    return
}

# 2. 确定分支
if (-not $SourceBranch) { $SourceBranch = git rev-parse --abbrev-ref HEAD }

# 3. 推送代码
Write-Host "--- Step 1: Pushing $SourceBranch ---"
git push origin $SourceBranch --force

if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ Push failed. If it's a secret error, you may need to 'git commit --amend' to remove the history of the token."
    return
}

# 4. 自动创建 PR
Write-Host "--- Step 2: Creating PR ---"
$prTitle = "[$SessionId] Feature Update"
$prBody = "Auto-generated PR`nSession: $SessionId"

# 检查 PR 是否存在，不存在则直接创建
$existing = gh pr list --head $SourceBranch --base $TargetBranch --json url --jq ".[0].url"
if ($existing) {
    Write-Host "✅ PR already exists: $existing"
} else {
    gh pr create --base $TargetBranch --head $SourceBranch --title $prTitle --body $prBody
    if ($LASTEXITCODE -eq 0) {
        Write-Host "✅ PR Created Successfully!"
    }
}
