# Serica Chocolatey 卸载脚本
$package = Get-PackageParameter
Uninstall-ChocolateyZipPackage 'serica.portable' (Split-Path -parent $MyInvocation.MyCommand.Definition)
