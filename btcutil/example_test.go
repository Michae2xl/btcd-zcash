package btcutil_test

import (
	"fmt"
	"math"

	"github.com/btcsuite/btcd/btcutil"
)

func ExampleAmount() {

	a := btcutil.Amount(0)
	fmt.Println("Zero zatoshi:", a)

	a = btcutil.Amount(1e8)
	fmt.Println("100,000,000 zatoshis:", a)

	a = btcutil.Amount(1e5)
	fmt.Println("100,000 zatoshis:", a)
	// Output:
	// Zero zatoshi: 0 ZEC
	// 100,000,000 zatoshis: 1 ZEC
	// 100,000 zatoshis: 0.00100000 ZEC
}

func ExampleNewAmount() {
	amountOne, err := btcutil.NewAmount(1)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(amountOne) //Output 1

	amountFraction, err := btcutil.NewAmount(0.01234567)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(amountFraction) //Output 2

	amountZero, err := btcutil.NewAmount(0)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(amountZero) //Output 3

	amountNaN, err := btcutil.NewAmount(math.NaN())
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(amountNaN) //Output 4

	// Output: 1 ZEC
	// 0.01234567 ZEC
	// 0 ZEC
	// invalid bitcoin amount
}

func ExampleAmount_unitConversions() {
	amount := btcutil.Amount(44433322211100)

	fmt.Println("zatoshi to kBTC:", amount.Format(btcutil.AmountKiloBTC))
	fmt.Println("zatoshi to ZEC:", amount)
	fmt.Println("zatoshi to MilliBTC:", amount.Format(btcutil.AmountMilliBTC))
	fmt.Println("zatoshi to MicroBTC:", amount.Format(btcutil.AmountMicroBTC))
	fmt.Println("zatoshi to zatoshi:", amount.Format(btcutil.AmountSatoshi))

	// Output:
	// zatoshi to kBTC: 444.333222111 kBTC
	// zatoshi to ZEC: 444333.22211100 ZEC
	// zatoshi to MilliBTC: 444333222.111 mBTC
	// zatoshi to MicroBTC: 444333222111 μZEC
	// zatoshi to zatoshi: 44433322211100 zatoshi
}
