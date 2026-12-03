package ldghl_test

import (
	"sort"
	"testing"
	"time"

	ldghl "ld-backend/internal/impl/back/ghl"
	ldcfg "ld-backend/internal/impl/core/cfg"
	ldspec "ld-backend/internal/spec"

	"github.com/stretchr/testify/require"
)

// testSimulatorPort is the port of the simulator of these tests, not the
// default one, as the tests of the GHL api package run the simulator on it
// at the same time.
const testSimulatorPort = 8686

// maxPages bounds the paging loops, so a cursor that never ends fails the
// test instead of hanging it.
const maxPages = 1000

var cfgServ = ldcfg.NewConfigService()

// testConfig is the GHL test configuration on the port of these tests,
// without the delay of the simulator answers, so the tests reading all the
// generated data stay fast.
func testConfig() ldspec.GHLTestConfig {
	cfg := cfgServ.GHLTestConfig(ldspec.TestNetworkInternal)
	cfg.SimulatorPort = testSimulatorPort
	cfg.SimulatorDelay = 0
	return cfg
}

// newTestContext runs a simulator with generated data of the size, without
// installing the app; it is closed when the test ends.
func newTestContext(t *testing.T, size ldspec.GHLDataSize) *ldghl.GHLTestContext {
	t.Helper()
	ctx, err := ldghl.NewGHLTestContextWithCfg(testConfig(), size)
	require.NoError(t, err)
	t.Cleanup(ctx.Close)
	return ctx
}

// newLocationContext runs a simulator with generated data of the size, with
// the app installed in the first company and the service of its first
// location, on a mock provider; it is closed when the test ends.
func newLocationContext(t *testing.T, size ldspec.GHLDataSize) *ldghl.GHLLocationTestContext {
	t.Helper()
	ctx, err := ldghl.NewGHLLocationTestContext(testConfig(), size, nil)
	require.NoError(t, err)
	t.Cleanup(ctx.Close)
	return ctx
}

// exportAll reads all the pages of a calls export, checking that every page
// keeps to the limit.
func exportAll(t *testing.T, limit int, export func(cursor *string) ([]*ldspec.GHLCall, *string, error)) []*ldspec.GHLCall {
	t.Helper()
	result := []*ldspec.GHLCall{}
	var cursor *string
	for range maxPages {
		calls, next, err := export(cursor)
		require.NoError(t, err)
		require.LessOrEqual(t, len(calls), limit, "a page has more calls than the limit")
		result = append(result, calls...)
		if next == nil {
			return result
		}
		cursor = next
	}
	require.Fail(t, "the calls export never ended")
	return nil
}

// searchAllContacts reads all the pages of the contacts search.
func searchAllContacts(t *testing.T, location ldspec.GHLLocationService) []*ldspec.GHLContact {
	t.Helper()
	result := []*ldspec.GHLContact{}
	var cursor *ldspec.GHLContactSearchAfter
	for range maxPages {
		contacts, next, err := location.SearchContacts(cursor)
		require.NoError(t, err)
		result = append(result, contacts...)
		if next == nil {
			return result
		}
		cursor = next
	}
	require.Fail(t, "the contacts search never ended")
	return nil
}

// filterCalls returns the calls that pass keep.
func filterCalls(calls []*ldspec.GHLCall, keep func(*ldspec.GHLCall) bool) []*ldspec.GHLCall {
	result := []*ldspec.GHLCall{}
	for _, call := range calls {
		if keep(call) {
			result = append(result, call)
		}
	}
	return result
}

// filterOpportunities returns the opportunities that pass keep.
func filterOpportunities(opportunities []*ldspec.GHLOpportunity, keep func(*ldspec.GHLOpportunity) bool) []*ldspec.GHLOpportunity {
	result := []*ldspec.GHLOpportunity{}
	for _, opportunity := range opportunities {
		if keep(opportunity) {
			result = append(result, opportunity)
		}
	}
	return result
}

// requireNewestFirst checks that the calls go from the newest to the oldest.
func requireNewestFirst(t *testing.T, calls []*ldspec.GHLCall) {
	t.Helper()
	for i := 1; i < len(calls); i++ {
		require.False(t, calls[i].Time.After(*calls[i-1].Time), "call %d is newer than call %d", i, i-1)
	}
}

// requireUniqueCalls checks that no call is returned twice, as by
// overlapping pages.
func requireUniqueCalls(t *testing.T, calls []*ldspec.GHLCall) {
	t.Helper()
	seen := make(map[string]bool, len(calls))
	for _, call := range calls {
		require.False(t, seen[call.Id], "call %s returned twice", call.Id)
		seen[call.Id] = true
	}
}

// middleTime is the time halfway through the calls, truncated to the second
// as the export dates are.
func middleTime(calls []*ldspec.GHLCall) time.Time {
	times := make([]time.Time, 0, len(calls))
	for _, call := range calls {
		times = append(times, *call.Time)
	}
	sort.Slice(times, func(i, j int) bool { return times[i].Before(times[j]) })
	return times[len(times)/2].Truncate(time.Second)
}

// sampleIndexes are up to count indexes spread over n items, always with the
// first and the last one.
func sampleIndexes(n int, count int) []int {
	if n <= count {
		result := make([]int, n)
		for i := range n {
			result[i] = i
		}
		return result
	}
	result := make([]int, 0, count)
	for i := range count {
		result = append(result, i*(n-1)/(count-1))
	}
	return result
}
