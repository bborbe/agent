// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package claude_test

import (
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/format"
)

//go:generate go run github.com/maxbrunsfeld/counterfeiter/v6@v6.12.2 -generate
func TestClaude(t *testing.T) {
	time.Local = time.UTC
	format.TruncatedDiff = false
	RegisterFailHandler(Fail)
	suiteConfig, reporterConfig := GinkgoConfiguration()
	// 120s, not 60s: the suite spawns real `claude` subprocesses, and under
	// -race (which `make test` runs) it sits within seconds of the old bound —
	// measured 2026-12-11, the suite timed out at 60s with 138 specs passed and
	// none failing. The wrapper-runner specs added no slow work; the suite was
	// already at the edge.
	suiteConfig.Timeout = 120 * time.Second
	RunSpecs(t, "Claude Suite", suiteConfig, reporterConfig)
}
