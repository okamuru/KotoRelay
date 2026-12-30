# Run only on the disposable Windows ARM64 test runner. Only synthetic prompts are used.
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
if ($env:GITHUB_ACTIONS -ne 'true' -or (go env GOARCH) -ne 'arm64') { throw 'Requires ARM64 CI' }

function Get-VerifiedFile($Url, $File, $Digest) {
    curl.exe -fsSL --retry 2 --max-time 480 $Url -o $File
    if ((Get-FileHash $File).Hash -ne $Digest) { throw "Unexpected hash for $File" }
}

$test = Join-Path $env:RUNNER_TEMP 'arm64-inference'
New-Item $test -ItemType Directory | Out-Null
Get-VerifiedFile 'https://github.com/ollama/ollama/releases/download/v0.40.26/ollama-windows-arm64.zip' "$test/runtime.zip" 'fe1fd4d173883f2f4cc2dee2b33df05412afdc7ca4635690a3048aaa67687984'
tar -xf "$test/runtime.zip" -C $test lib/ollama
$files = Get-ChildItem "$test/lib/ollama" -File | Where-Object { $_.Name -eq 'llama-server.exe' -or ($_.Extension -eq '.dll' -and $_.Name -notmatch 'quantize') }
if ($files.Count -ne 11) { throw 'Unexpected runtime contents' }
foreach ($file in $files) {
    $sig = Get-AuthenticodeSignature -FilePath $file.FullName
    Write-Host $file.Name $sig.Status $sig.SignerCertificate.Subject
    if ($sig.Status -ne 'Valid' -or $sig.SignerCertificate.Subject -notmatch 'CN=Ollama Inc\.') { throw "Invalid signature on $file" }
}
foreach ($folder in 'cpu','engine') {
    New-Item "$test/$folder" -ItemType Directory | Out-Null
    $files | Copy-Item -Destination "$test/$folder"
}
Get-VerifiedFile 'https://huggingface.co/LiquidAI/LFM2-350M-ENJP-MT-GGUF/resolve/889c88c3d3681b4f342ae210a1d2a1369aba0e10/LFM2-350M-ENJP-MT-Q5_K_M.gguf' "$test/fast.gguf" '36ec56edd233e86f85746cd465b00efdc6229af368839db724e05518aeac9b5f'
Copy-Item ./KotoRelay.exe $test
$env:LOCALAPPDATA = "$test/data"
$p = Start-Process "$test/KotoRelay.exe" -ArgumentList '--self-test','game','normal' -PassThru -Wait
if ($p.ExitCode -ne 0) { throw 'Self-test process failed' }
$lines = Get-Content "$test/data/KotoRelay/self-test.txt"
$lines | Write-Output
if (($lines -match '=>').Count -ne 12 -or ($lines -notmatch '<nil>$').Count -gt 0 -or ($lines -match '=>\s+\d+[.\d]*(ms|s) ').Count -gt 0) { throw 'Incomplete inference' }
