# Create folder structure
$folders = @(
    "cmd\server",
    "internal\auth",
    "internal\handlers",
    "internal\models",
    "internal\services",
    "internal\middleware",
    "pkg\database",
    "pkg\logger",
    "pkg\config",
    "web\static",
    "web\templates",
    "deployments\docker",
    "scripts",
    "docs"
)

foreach ($f in $folders) {
    New-Item -ItemType Directory -Path $f -Force | Out-Null
}

# Create empty files
$files = @(
    "cmd\server\main.go",
    "go.mod",
    "go.sum",
    ".gitignore",
    "README.md"
)

foreach ($f in $files) {
    if (-not (Test-Path $f)) {
        New-Item -ItemType File -Path $f | Out-Null
    }
}
