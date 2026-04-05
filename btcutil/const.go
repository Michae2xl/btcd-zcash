// Copyright (c) 2013-2014 The btcsuite developers
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

package btcutil

const (
	// zatoshiPerBitcent is the number of zatoshi in one bitcoin cent.
	zatoshiPerBitcent = 1e6

	// zatoshiPerBitcoin is the number of zatoshi in one bitcoin (1 ZEC).
	zatoshiPerBitcoin = 1e8

	// MaxSatoshi is the maximum transaction amount allowed in zatoshi.
	MaxSatoshi = 21e6 * zatoshiPerBitcoin
)
