package gcassert

var sink interface{}

func escapingCall() {
	sink = noInlineNumber(1000)
}

// This assertion should fail, because noInlineNumber is never inlined. This is
// a regression test to assert that it does fail even though the compiler
// reports that the result of the call escapes to the heap at the same position
// as the call.

//gcassert:inline
//go:noinline
func noInlineNumber(n int) int {
	return n
}
