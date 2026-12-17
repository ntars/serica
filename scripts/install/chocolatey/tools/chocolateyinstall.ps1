# Serica Chocolatey 安装脚本
$ErrorActionPreference = 'Stop'
$package = Get-PackageParameter
$toolsDir = Split-Path -parent $MyInvocation.MyCommand.Definition

# 从 GitHub Release 下载
$url = "https://github.com/serica-lang/serica/releases/download/1.0.0/serica-windows-amd64.zip"
Install-ChocolateyZipPackage 'serica.portable' $url $toolsDir
Get-ChildItem $toolsDir -Recurse | ForEach-Object {
  if ($_.Extension -eq '.exe' -or $_.Name -eq 'serica') {
    Install-ChocolateyPath $toolsDir -machine
  }
}
