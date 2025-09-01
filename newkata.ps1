param (
    [Parameter(Mandatory = $true)]
    [string]$Url
)

# Extract Kata ID from URL
if ($Url -match '/kata/([^/]+)') {
    $KataId = $matches[1]
} else {
    Write-Error "Could not extract kata ID from URL"
    exit 1
}

# Fetch Kata JSON
$KataJson = Invoke-RestMethod -Uri "https://www.codewars.com/api/v1/code-challenges/$KataId"

# Extract Values
$KataName           = $KataJson.name
$KataNameNoSpace    = ($KataName -replace '\s', '')
$Kyu                = ($KataJson.rank.name -replace ' ', '-')
$Folder             = $KataJson.slug
$BaseDir            = Join-Path $Kyu $Folder

Write-Output "Creating kata folder: $BaseDir"
New-Item -ItemType Directory -Force -Path $BaseDir | Out-Null

# README.md
$Description = $KataJson.description
$Readme = @"
# $KataName

**Kata:** [$KataName]($Url)

## Description:

$Description
"@
Set-Content -Path (Join-Path $BaseDir "README.md") -Value $Readme

# main.go
$PackageName = ($Folder.ToLower() -replace '[^a-z0-9_]', '')
$MainGo = @"
package $PackageName

func Solution() {
    // TODO: Implement
}
"@
Set-Content -Path (Join-Path $BaseDir "main.go") -Value $MainGo

# main_test.go
$MainTestGo = @"
package $PackageName

import "testing"

func TestSolution(t *testing.T) {
    // TODO: Add tests
}
"@
Set-Content -Path (Join-Path $BaseDir "main_test.go") -Value $MainTestGo

# ginkgo_suite_test.go
$GinkgoPackageName = "${PackageName}_test"
$GinkgoSuite = @"
package $GinkgoPackageName

import (
    "testing"

    . "github.com/onsi/ginkgo/v2"
    . "github.com/onsi/gomega"
)

func Test$KataNameNoSpace(t *testing.T) {
    RegisterFailHandler(Fail)
    RunSpecs(t, "$KataNameNoSpace Suite")
}
"@
Set-Content -Path (Join-Path $BaseDir "ginkgo_suite_test.go") -Value $GinkgoSuite

# ginkgo_test.go
$GinkgoTest = @"
package $GinkgoPackageName

import (
    . "github.com/dweatherstone/codewars-golang/$BaseDir"
    . "github.com/onsi/ginkgo/v2"
    . "github.com/onsi/gomega"
)

var _ = Describe("Basic tests", func() {
    // TODO: Add the tests here...
})
"@
Set-Content -Path (Join-Path $BaseDir "ginkgo_test.go") -Value $GinkgoTest

Write-Output "Kata skeleton created in $BaseDir"