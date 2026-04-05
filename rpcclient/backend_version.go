package rpcclient

import "strings"

// BackendVersion defines an interface to handle the version of the backend
// used by the client.
type BackendVersion interface {
	// String returns a human-readable backend version.
	String() string

	// SupportUnifiedSoftForks returns true if the backend supports the
	// unified softforks format.
	SupportUnifiedSoftForks() bool

	// SupportTestMempoolAccept returns true if the backend supports the
	// testmempoolaccept RPC.
	SupportTestMempoolAccept() bool

	// SupportGetTxSpendingPrevOut returns true if the backend supports the
	// gettxspendingprevout RPC.
	SupportGetTxSpendingPrevOut() bool
}

// BitcoindVersion represents the version of the zcashd the client is
// currently connected to.
type BitcoindVersion uint8

const (
	// BitcoindPre19 represents a zcashd version before 0.19.0.
	BitcoindPre19 BitcoindVersion = iota

	// BitcoindPre22 represents a zcashd version equal to or greater than
	// 0.19.0 and smaller than 22.0.0.
	BitcoindPre22

	// BitcoindPre24 represents a zcashd version equal to or greater than
	// 22.0.0 and smaller than 24.0.0.
	BitcoindPre24

	// BitcoindPre25 represents a zcashd version equal to or greater than
	// 24.0.0 and smaller than 25.0.0.
	BitcoindPre25

	// BitcoindPre25 represents a zcashd version equal to or greater than
	// 25.0.0.
	BitcoindPost25
)

// String returns a human-readable backend version.
func (b BitcoindVersion) String() string {
	switch b {
	case BitcoindPre19:
		return "zcashd 0.19 and below"

	case BitcoindPre22:
		return "zcashd v0.19.0-v22.0.0"

	case BitcoindPre24:
		return "zcashd v22.0.0-v24.0.0"

	case BitcoindPre25:
		return "zcashd v24.0.0-v25.0.0"

	case BitcoindPost25:
		return "zcashd v25.0.0 and above"

	default:
		return "unknown"
	}
}

// SupportUnifiedSoftForks returns true if the backend supports the unified
// softforks format.
func (b BitcoindVersion) SupportUnifiedSoftForks() bool {
	// Versions of zcashd on or after v0.19.0 use the unified format.
	return b > BitcoindPre19
}

// SupportTestMempoolAccept returns true if zcashd version is 22.0.0 or
// above.
func (b BitcoindVersion) SupportTestMempoolAccept() bool {
	return b > BitcoindPre22
}

// SupportGetTxSpendingPrevOut returns true if zcashd version is 24.0.0 or
// above.
func (b BitcoindVersion) SupportGetTxSpendingPrevOut() bool {
	return b > BitcoindPre24
}

// Compile-time checks to ensure that BitcoindVersion satisfy the
// BackendVersion interface.
var _ BackendVersion = BitcoindVersion(0)

const (
	// zcashd19Str is the string representation of zcashd v0.19.0.
	zcashd19Str = "0.19.0"

	// zcashd22Str is the string representation of zcashd v22.0.0.
	zcashd22Str = "22.0.0"

	// zcashd24Str is the string representation of zcashd v24.0.0.
	zcashd24Str = "24.0.0"

	// zcashd25Str is the string representation of zcashd v25.0.0.
	zcashd25Str = "25.0.0"

	// zcashdVersionPrefix specifies the prefix included in every zcashd
	// version exposed through GetNetworkInfo.
	zcashdVersionPrefix = "/zatoshi:"

	// zcashdVersionSuffix specifies the suffix included in every zcashd
	// version exposed through GetNetworkInfo.
	zcashdVersionSuffix = "/"
)

// parseBitcoindVersion parses the zcashd version from its string
// representation.
func parseBitcoindVersion(version string) BitcoindVersion {
	// Trim the version of its prefix and suffix to determine the
	// appropriate version number.
	version = strings.TrimPrefix(
		strings.TrimSuffix(version, zcashdVersionSuffix),
		zcashdVersionPrefix,
	)
	switch {
	case version < zcashd19Str:
		return BitcoindPre19

	case version < zcashd22Str:
		return BitcoindPre22

	case version < zcashd24Str:
		return BitcoindPre24

	case version < zcashd25Str:
		return BitcoindPre25

	default:
		return BitcoindPost25
	}
}

// BtcdVersion represents the version of the btcd the client is currently
// connected to.
type BtcdVersion int32

const (
	// BtcdPre2401 describes a btcd version before 0.24.1, which doesn't
	// include the `testmempoolaccept` and `gettxspendingprevout` RPCs.
	BtcdPre2401 BtcdVersion = iota

	// BtcdPost2401 describes a btcd version equal to or greater than
	// 0.24.1.
	BtcdPost2401
)

// String returns a human-readable backend version.
func (b BtcdVersion) String() string {
	switch b {
	case BtcdPre2401:
		return "btcd 24.0.0 and below"

	case BtcdPost2401:
		return "btcd 24.1.0 and above"

	default:
		return "unknown"
	}
}

// SupportUnifiedSoftForks returns true if the backend supports the unified
// softforks format.
//
// NOTE: always true for btcd as we didn't track it before.
func (b BtcdVersion) SupportUnifiedSoftForks() bool {
	return true
}

// SupportTestMempoolAccept returns true if btcd version is 24.1.0 or above.
func (b BtcdVersion) SupportTestMempoolAccept() bool {
	return b > BtcdPre2401
}

// SupportGetTxSpendingPrevOut returns true if btcd version is 24.1.0 or above.
func (b BtcdVersion) SupportGetTxSpendingPrevOut() bool {
	return b > BtcdPre2401
}

// Compile-time checks to ensure that BtcdVersion satisfy the BackendVersion
// interface.
var _ BackendVersion = BtcdVersion(0)

const (
	// btcd2401Val is the int representation of btcd v0.24.1.
	btcd2401Val = 240100
)

// parseBtcdVersion parses the btcd version from its string representation.
func parseBtcdVersion(version int32) BtcdVersion {
	switch {
	case version < btcd2401Val:
		return BtcdPre2401

	default:
		return BtcdPost2401
	}
}
