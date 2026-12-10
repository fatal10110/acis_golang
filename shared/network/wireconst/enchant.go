package wireconst

// EnchantResult is the result code carried by EnchantResult.
type EnchantResult int32

const (
	EnchantResultSuccess            EnchantResult = 0
	EnchantResultBrokenWithCrystals EnchantResult = 1
	EnchantResultCancelled          EnchantResult = 2
	EnchantResultUnsuccess          EnchantResult = 3
	EnchantResultBrokenNoCrystals   EnchantResult = 4
)
