<#
Installs one package of bondstone, the engine or the library, into a prefix, on Windows.

  install.ps1 [library] [-Version <version>] [-From <folder>] [-Prefix <folder>]

Without library it installs the engine. Without -Version it installs the highest version that is no
pre-release, among the tags of the repository. Without -From it fetches the archive and SHA256SUMS
from the version's GitHub release; with it, it takes both from that folder. Without -Prefix it
installs the library beside the bondstone that PATH finds, and otherwise into
%LOCALAPPDATA%\Programs\bondstone. The archive is verified against SHA256SUMS before anything is
changed. It runs in Windows PowerShell 5.1 and in PowerShell 7.
#>
param(
    [Parameter(Position = 0)][string]$Package = 'engine',
    [string]$Version = '',
    [string]$From = '',
    [string]$Prefix = ''
)

# The repository whose releases this script reads. The release workflow sets it to the repository
# that it publishes into.
$Repository = 'bondstone/bondstone'

$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'

# Get-LatestVersion gives the highest version without a pre-release part among the tags of the package.
function Get-LatestVersion([string]$TagPrefix) {
    if (-not (Get-Command git -ErrorAction SilentlyContinue)) {
        throw 'git was not found on PATH; install it, or name a version with -Version'
    }
    $lines = & git ls-remote --tags --refs "https://github.com/$Repository"
    if ($LASTEXITCODE -ne 0) {
        throw "the versions of https://github.com/$Repository cannot be listed; nothing was changed"
    }
    $pattern = 'refs/tags/' + [regex]::Escape($TagPrefix) + '(\d+\.\d+\.\d+)$'
    $found = @($lines | ForEach-Object { if ($_ -match $pattern) { [version]$Matches[1] } } | Sort-Object)
    if ($found.Count -eq 0) {
        throw "https://github.com/$Repository has no tag $TagPrefix<version> without a pre-release part"
    }
    return $found[-1].ToString()
}

# Get-File puts a file of the release, or of the folder that -From names, into a folder.
function Get-File([string]$Name, [string]$Into, [string]$Tag) {
    if ($From) {
        $path = Join-Path $From $Name
        if (-not (Test-Path -LiteralPath $path -PathType Leaf)) {
            throw "$From holds no $Name; nothing was changed"
        }
        Copy-Item -LiteralPath $path -Destination (Join-Path $Into $Name)
        return
    }
    $url = "https://github.com/$Repository/releases/download/$Tag/$Name"
    try {
        [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
        Invoke-WebRequest -UseBasicParsing -Uri $url -OutFile (Join-Path $Into $Name)
    } catch {
        throw "$url cannot be fetched; nothing was changed"
    }
}

# Set-Folder puts the folder $New where the folder $Target belongs, as a whole, so that nothing of
# an earlier installation is left in it.
function Set-Folder([string]$New, [string]$Target) {
    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $Target) | Out-Null
    foreach ($leftover in "$Target.new", "$Target.old") {
        if (Test-Path -LiteralPath $leftover) { Remove-Item -LiteralPath $leftover -Recurse -Force }
    }
    Copy-Item -LiteralPath $New -Destination "$Target.new" -Recurse
    if (Test-Path -LiteralPath $Target) {
        Rename-Item -LiteralPath $Target -NewName (Split-Path -Leaf "$Target.old")
    }
    Rename-Item -LiteralPath "$Target.new" -NewName (Split-Path -Leaf $Target)
    if (Test-Path -LiteralPath "$Target.old") { Remove-Item -LiteralPath "$Target.old" -Recurse -Force }
}

# Install-Package replaces the files of the package in the prefix by those unpacked in $New.
# bondstone: REQ-SET-005
function Install-Package([string]$New, [string]$Into) {
    if ($Package -eq 'engine') {
        $bin = Join-Path $Into 'bin'
        New-Item -ItemType Directory -Force -Path $bin | Out-Null
        Copy-Item -LiteralPath (Join-Path $New 'bin\bondstone.exe') -Destination (Join-Path $bin 'bondstone.exe') -Force
        Set-Folder (Join-Path $New 'share\bondstone\skill') (Join-Path $Into 'share\bondstone\skill')
        Set-Folder (Join-Path $New 'share\doc\bondstone') (Join-Path $Into 'share\doc\bondstone')
    } else {
        Set-Folder (Join-Path $New 'share\bondstone\library') (Join-Path $Into 'share\bondstone\library')
        Set-Folder (Join-Path $New 'share\doc\bondstone-library') (Join-Path $Into 'share\doc\bondstone-library')
    }
}

$tmp = $null
try {
    if ($Package -ne 'engine' -and $Package -ne 'library') {
        throw "unknown argument $Package; give [library] [-Version <version>] [-From <folder>] [-Prefix <folder>]"
    }
    $tagPrefix = if ($Package -eq 'library') { 'library-v' } else { 'v' }
    if (-not $Version) { $Version = Get-LatestVersion $tagPrefix }
    if ($Version -notmatch '^[0-9A-Za-z.-]+$') { throw "$Version is not a version, such as 1.0.0" }

    if ($Package -eq 'library') {
        $archive = "bondstone-library-$Version.zip"
    } else {
        $machine = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
        switch ($machine) {
            'AMD64' { $arch = 'amd64' }
            'ARM64' { $arch = 'arm64' }
            default { throw "there is no archive for $machine" }
        }
        $archive = "bondstone-$Version-windows-$arch.zip"
    }

    if (-not $Prefix) {
        $found = if ($Package -eq 'library') { Get-Command bondstone -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1 }
        if ($found) {
            $Prefix = Split-Path -Parent (Split-Path -Parent $found.Source)
        } else {
            $Prefix = Join-Path $env:LOCALAPPDATA 'Programs\bondstone'
        }
    }
    $Prefix = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($Prefix)

    $tmp = Join-Path ([IO.Path]::GetTempPath()) ('bondstone-install-' + [Guid]::NewGuid().ToString())
    New-Item -ItemType Directory -Path $tmp | Out-Null
    Get-File $archive $tmp "$tagPrefix$Version"
    Get-File 'SHA256SUMS' $tmp "$tagPrefix$Version"

    $expected = $null
    foreach ($line in Get-Content -LiteralPath (Join-Path $tmp 'SHA256SUMS')) {
        $parts = $line -split '  ', 2
        if ($parts.Count -eq 2 -and $parts[1] -eq $archive) { $expected = $parts[0] }
    }
    if (-not $expected) { throw "SHA256SUMS lists no $archive; nothing was changed" }
    $actual = (Get-FileHash -LiteralPath (Join-Path $tmp $archive) -Algorithm SHA256).Hash
    if ($actual -ne $expected) { throw "$archive does not match its checksum in SHA256SUMS; nothing was changed" }

    $unpacked = Join-Path $tmp 'unpacked'
    Expand-Archive -LiteralPath (Join-Path $tmp $archive) -DestinationPath $unpacked

    # Only from here on is the prefix touched: the archive is verified and unpacked.
    Install-Package $unpacked $Prefix

    Write-Output "installed $Package $Version into $Prefix"
    $bin = Join-Path $Prefix 'bin'
    if (($env:PATH -split ';') -notcontains $bin) {
        Write-Output "Add $bin to PATH, such as with: `$env:PATH = `"$bin;`$env:PATH`""
    }
} catch {
    [Console]::Error.WriteLine("install: $($_.Exception.Message)")
    exit 1
} finally {
    if ($tmp -and (Test-Path -LiteralPath $tmp)) { Remove-Item -LiteralPath $tmp -Recurse -Force }
}
exit 0
