$ErrorActionPreference = "Stop"
$RootDir = Split-Path -Parent $MyInvocation.MyCommand.Path

& node (Join-Path $RootDir "start.mjs") @args
exit $LASTEXITCODE
