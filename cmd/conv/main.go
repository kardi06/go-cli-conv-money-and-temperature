package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/kardi06/go-cli-conv-money-and-temperature/internal/money"
	"github.com/kardi06/go-cli-conv-money-and-temperature/internal/temp"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "temp":
		os.Exit(runTemp(os.Args[2:]))
	case "money":
		os.Exit(runMoney(os.Args[2:]))
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "Usage")
	fmt.Fprintln(os.Stderr, "  conv temp  --from C|F|K   --to C|F|K   --value <number>")
	fmt.Fprintln(os.Stderr, "  conv money --from <CUR>   --to <CUR>   --amount <decimal>")
}

func runTemp(args []string) int {
	fs := flag.NewFlagSet("temp", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	from := fs.String("from", "", "source scale (C|F|K)")
	to := fs.String("to", "", "target scale (C|F|K)")
	val := fs.String("value", "", "value to convert (number)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *from == "" || *to == "" || *val == "" {
		fmt.Fprintln(os.Stderr, "error: --from, --to, and --value are required")
		fs.Usage()
		return 2
	}
	fScale, err := temp.ParseScale(*from)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 2
	}
	tScale, err := temp.ParseScale(*to)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 2
	}
	num, err := strconv.ParseFloat(*val, 64)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error: invalid --value (must be a number)")
		return 2
	}

	out, err := temp.Convert(fScale, tScale, num)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	fmt.Printf("%.6f\n", out)
	return 0
}

func runMoney(args []string) int {
	fs := flag.NewFlagSet("money", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	from := fs.String("from", "", "source currency code (e.g., IDR, USD, EUR)")
	to := fs.String("to", "", "target currency code (e.g., USD, IDR, EUR)")
	amt := fs.String("amount", "", "amount in decimal (e.g., 1500000 or 1234.56)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *from == "" || *to == "" || *amt == "" {
		fmt.Fprintln(os.Stderr, "error: --from, --to, and --amount are required")
		fs.Usage()
		return 2
	}

	cents, err := money.ParseToCents(*amt)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 2
	}

	rates := money.ExampleRates() // static, for exercise only
	out, err := money.ConvertCents(*from, *to, cents, rates)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}

	fmt.Println(money.FormatCents(out, *to))
	return 0
}
