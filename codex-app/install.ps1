$ErrorActionPreference='Stop'
$root=if($env:CODEX_HOME){$env:CODEX_HOME}else{Join-Path $HOME '.codex'}
$dest=Join-Path $root 'skills\waykey-connector'
if(Test-Path -LiteralPath $dest){throw 'Skill already installed. Disconnect and back it up before replacing it.'}
$files='SKILL.md','scripts\watch.cjs','scripts\waykey.ps1'
foreach($rel in $files){if(!(Test-Path -LiteralPath (Join-Path "$PSScriptRoot\waykey-connector" $rel) -PathType Leaf)){throw "Missing $rel"}}
New-Item -ItemType Directory -Path "$dest\scripts" -Force | Out-Null
foreach($rel in $files){
 $source=Join-Path "$PSScriptRoot\waykey-connector" $rel
 $target=Join-Path $dest $rel
 Copy-Item -LiteralPath $source -Destination $target
 if((Get-FileHash -LiteralPath $target).Hash -ne (Get-FileHash -LiteralPath $source).Hash){throw 'Copy failed'}
}
"Installed $dest"
