#!/bin/bash
# Usage: ./newkata.sh <kata-url>

URL=$1

if [ -z "$URL" ]; then
  echo "Usage: $0 <kata-url>"
  exit 1
fi


KATA_ID=$(echo "$URL" | sed -E 's#.*/kata/([^/]+).*#\1#')
KATA_JSON=$(curl -s "https://www.codewars.com/api/v1/code-challenges/$KATA_ID")
KATA_NAME_NO_SPACE=$(echo "$KATA_JSON" | jq -r '.name' | sed 's/[[:space:]]//g')
KYU=$(echo "$KATA_JSON" | jq -r '.rank.name' | tr ' ' '-')
FOLDER=$(echo "$KATA_JSON" | jq -r '.slug')
BASE_DIR="$KYU/$FOLDER"

echo "Creating kata folder: $BASE_DIR"
mkdir -p "$BASE_DIR"

# README.md
DESCRIPTION=$(echo "$KATA_JSON" | jq -r '.description')
KATA_NAME=$(echo "$KATA_JSON" | jq -r '.name')

cat > "$BASE_DIR/README.md" <<EOL
# $KATA_NAME

**Kata:** [$KATA_NAME]($URL)

## Description:

$DESCRIPTION
EOL

# main.go

PACKAGE_NAME=$(echo "$FOLDER" | tr '[:upper:]' '[:lower:]' | sed 's/[^a-z0-9_]//g')

cat > "$BASE_DIR/main.go" <<EOL
package $PACKAGE_NAME

func Solution() {
  // TODO: Implement
}
EOL

# main_test.go
cat > "$BASE_DIR/main_test.go" <<EOL
package $PACKAGE_NAME

import "testing"

func TestSolution(t *testing.T) {
  // TODO: add tests
}
EOL

# Ginkgo tests
GINKGO_PACKAGE_NAME="${PACKAGE_NAME}_test"

# ginkgo_suite_test.go
cat > "$BASE_DIR/ginkgo_suite_test.go" <<EOL
package $GINKGO_PACKAGE_NAME

import (
  "testing"

  . "github.com/onsi/ginkgo/v2"
  . "github.com/onsi/gomega"
)

func Test$KATA_NAME_NO_SPACE (t *testing.T) {
  RegisterFailHandler(Fail)
  RunSpecs(t, "$KATA_NAME_NO_SPACE Suite")
}
EOL

# ginkgo_test.go
cat > "$BASE_DIR/ginkgo_test.go" <<EOL
package $GINKGO_PACKAGE_NAME

import (
  . "github.com/dweatherstone/codewars-golang/$BASE_DIR"
  . "github.com/onsi/ginkgo/v2"
  . "github.com/onsi/gomega"
)

var _ = Describe("Basic tests", func() {
  // TODO: Add the tests in here...
})
EOL

echo "Kata skeleton created in $BASE_DIR"
