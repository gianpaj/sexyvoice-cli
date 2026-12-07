[CmdletBinding()]
param(
    [ValidateSet('claude-code', 'codex', 'cursor', 'opencode')]
    [string]$Agent,

    [ValidatePattern('^v[0-9][0-9A-Za-z.+-]*$')]
    [string]$Version
)

$ErrorActionPreference = 'Stop'
if ($env:OS -ne 'Windows_NT') {
    throw 'Run this installer in PowerShell on Windows.'
}

$processor = $env:PROCESSOR_ARCHITEW6432
if (-not $processor) {
    $processor = $env:PROCESSOR_ARCHITECTURE
}
$target = switch ($processor) {
    'AMD64' { 'windows-amd64' }
    'ARM64' { 'windows-arm64' }
    default { throw "SexyVoice requires 64-bit Windows. Detected $processor." }
}

$releases = 'https://github.com/gianpaj/sexyvoice-cli/releases'
$release = if ($Version) { "download/$Version" } else { 'latest/download' }
$installDir = if ($env:SEXYVOICE_INSTALL) { $env:SEXYVOICE_INSTALL } else { Join-Path $HOME '.sexyvoice' }
$binDir = Join-Path ([IO.Path]::GetFullPath($installDir)) 'bin'
$exe = Join-Path $binDir 'sexyvoice.exe'
[void][IO.Directory]::CreateDirectory($binDir)
$download = Join-Path $binDir ([Guid]::NewGuid().ToString() + '.tmp')
try {
    Invoke-WebRequest -UseBasicParsing -Uri "$releases/$release/sexyvoice-$target.exe" -OutFile $download
    if ([IO.File]::Exists($exe)) {
        [IO.File]::Replace($download, $exe, [NullString]::Value)
    } else {
        [IO.File]::Move($download, $exe)
    }
} finally {
    [IO.File]::Delete($download)
}

# Keep expandable entries such as %USERPROFILE% in the user's PATH.
$environment = [Microsoft.Win32.Registry]::CurrentUser.CreateSubKey('Environment')
try {
    $userPath = $environment.GetValue('Path', '', 'DoNotExpandEnvironmentNames')
    $pathEntries = [Environment]::ExpandEnvironmentVariables($userPath) -split ';'
    if (($pathEntries | ForEach-Object { $_.TrimEnd('\') }) -notcontains $binDir) {
        if (-not ('SexyVoice.EnvironmentChange' -as [type])) {
            Add-Type -Namespace SexyVoice -Name EnvironmentChange -MemberDefinition @'
[System.Runtime.InteropServices.DllImport("user32.dll", CharSet = System.Runtime.InteropServices.CharSet.Unicode)]
public static extern System.IntPtr SendMessageTimeout(
    System.IntPtr window, uint message, System.IntPtr wParam, string lParam,
    uint flags, uint timeout, out System.IntPtr result);
'@
        }
        $environment.SetValue('Path', ($userPath.TrimEnd(';') + ';' + $binDir).TrimStart(';'), 'ExpandString')
        # Tell Explorer to reload the environment for newly launched apps.
        $result = [IntPtr]::Zero
        [void][SexyVoice.EnvironmentChange]::SendMessageTimeout(
            [IntPtr]0xffff, 0x001a, [IntPtr]::Zero, 'Environment', 2, 1000, [ref]$result)
    }
} finally {
    $environment.Dispose()
}
if ((($env:Path -split ';') | ForEach-Object { $_.TrimEnd('\') }) -notcontains $binDir) {
    $env:Path = "$binDir;$env:Path"
}

Write-Host "Installed SexyVoice at $exe."
if ($Agent) {
    $Agent = $Agent.ToLowerInvariant()
    & $exe setup $Agent
    if ($LASTEXITCODE -ne 0) {
        throw "Agent setup failed. Run sexyvoice setup $Agent to try again."
    }
}
