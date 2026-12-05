# Installs subflat on Windows (PowerShell 5.1 or 7).
# irm https://raw.githubusercontent.com/Mathi031/subflat/main/scripts/install.ps1 | iex
# Environment:
#   SUBFLAT_VERSION     a release without leading v (default: latest)
#   SUBFLAT_INSTALL_DIR where to put the binary (default: %LOCALAPPDATA%\Programs\subflat)
# The binary is checked against the release's checksums.txt before install.
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

$repo = 'Mathi031/subflat'
$dir = if ($env:SUBFLAT_INSTALL_DIR) { $env:SUBFLAT_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'Programs\subflat' }

switch ($env:PROCESSOR_ARCHITECTURE) {
	'AMD64' { $arch = 'amd64' }
	'ARM64' { $arch = 'arm64' }
	default { throw "install: unsupported architecture '$($env:PROCESSOR_ARCHITECTURE)' (supported: amd64, arm64)" }
}

$version = $env:SUBFLAT_VERSION
if (-not $version) {
	$req = [Net.WebRequest]::Create("https://github.com/$repo/releases/latest")
	$req.AllowAutoRedirect = $false
	$res = $req.GetResponse()
	$location = $res.Headers['Location']
	$res.Close()
	if (-not $location) { throw 'install: could not find the latest release' }
	$version = $location.Substring($location.LastIndexOf('/v') + 2)
}
$version = $version.TrimStart('v')
if ($version -notmatch '^\d') {
	throw "install: '$version' is not a release version"
}

$file = "subflat-windows-$arch.exe"
$base = "https://github.com/$repo/releases/download/v$version"
$tmp = Join-Path ([IO.Path]::GetTempPath()) ([IO.Path]::GetRandomFileName())
New-Item -ItemType Directory -Path $tmp | Out-Null
try {
	Write-Host "Downloading subflat $version for windows/$arch"
	Invoke-WebRequest -UseBasicParsing -Uri "$base/$file" -OutFile (Join-Path $tmp $file)
	Invoke-WebRequest -UseBasicParsing -Uri "$base/checksums.txt" -OutFile (Join-Path $tmp 'checksums.txt')

	$line = Get-Content (Join-Path $tmp 'checksums.txt') | Where-Object { $_ -match "^\S+\s+\*?$([regex]::Escape($file))$" } | Select-Object -First 1
	if (-not $line) { throw "install: checksums.txt has no entry for $file" }
	$want = ($line -split '\s+')[0]
	$got = (Get-FileHash -Algorithm SHA256 -Path (Join-Path $tmp $file)).Hash
	if ($got -ne $want.ToUpper()) { throw "install: checksum mismatch for $file; nothing was installed" }

	New-Item -ItemType Directory -Path $dir -Force | Out-Null
	Copy-Item -Path (Join-Path $tmp $file) -Destination (Join-Path $dir 'subflat.exe') -Force
} finally {
	Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}

$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
if (($userPath -split ';') -notcontains $dir) {
	[Environment]::SetEnvironmentVariable('Path', (($userPath, $dir | Where-Object { $_ }) -join ';'), 'User')
	$env:Path = "$env:Path;$dir"
	Write-Host "Added $dir to your user PATH (open a new terminal to use it)."
}
Write-Host "Installed in ${dir}:"
& (Join-Path $dir 'subflat.exe') --version
