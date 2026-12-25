package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheAPIReportsVersionStatus(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/version").AssertOK().AssertJSON(map[string]string{"api": "v1", "status": "ok"})
}
