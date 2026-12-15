param(
 [Parameter(Mandatory=$true,Position=0)]
 [ValidateSet('connect','transfer','disconnect','status','wait','reply','ack')]
 [string]$Action,
 [Parameter(Position=1)][string]$Id,
 [Parameter(Position=2)][string]$Text
)
$ErrorActionPreference='Stop'
$node=Join-Path $HOME '.cache\codex-runtimes\codex-primary-runtime\dependencies\node\bin\node.exe'
if(!(Test-Path -LiteralPath $node -PathType Leaf)){$node=(Get-Command node.exe -CommandType Application -ErrorAction Stop).Source}
[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false)
& $node (Join-Path $PSScriptRoot 'watch.cjs') $Action $Id $Text
exit $LASTEXITCODE
