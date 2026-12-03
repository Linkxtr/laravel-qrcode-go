package qrcode

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// BTC builds a BIP-21 Bitcoin payment QR payload (bitcoin:<address>?amount=<amount>...).
type BTC struct {
	address       string
	amount        string
	label         string
	hasLabel      bool
	message       string
	hasMessage    bool
	returnAddress string
	hasReturn     bool
	err           error
}

// NewBTC creates a BTC payload builder, validating non-empty address and non-negative decimal amount.
func NewBTC(address string, amount any) *BTC {
	trimmed := strings.TrimSpace(address)
	b := &BTC{address: trimmed}
	if trimmed == "" {
		b.err = wrapDataTypeErr("BTC", "Bitcoin address must be a non-empty string")
		return b
	}

	amtStr, err := formatPaymentAmount("BTC", amount, false)
	if err != nil {
		b.err = err
		return b
	}
	if !isPlainNonNegDecimal(amtStr) {
		b.err = wrapDataTypeErr("BTC", fmt.Sprintf("Bitcoin amount must be a positive decimal string. Provided value: %s", amtStr))
		return b
	}
	b.amount = amtStr
	return b
}

func (b *BTC) clone() *BTC { cp := *b; return &cp }

// Label sets an optional BIP-21 payment label.
func (b *BTC) Label(label string) *BTC {
	n := b.clone()
	n.label = label
	n.hasLabel = true
	return n
}

// Message sets an optional BIP-21 payment message.
func (b *BTC) Message(message string) *BTC {
	n := b.clone()
	n.message = message
	n.hasMessage = true
	return n
}

// ReturnAddress sets an optional BIP-21 return address (r= parameter).
func (b *BTC) ReturnAddress(addr string) *BTC {
	n := b.clone()
	n.returnAddress = addr
	n.hasReturn = true
	return n
}

// Payload encodes the BIP-21 URI or returns a validation error.
func (b *BTC) Payload() (string, error) {
	if b.err != nil {
		return "", b.err
	}
	params := [][2]string{{"amount", b.amount}}
	if b.hasLabel {
		params = append(params, [2]string{"label", b.label})
	}
	if b.hasMessage {
		params = append(params, [2]string{"message", b.message})
	}
	if b.hasReturn {
		params = append(params, [2]string{"r", b.returnAddress})
	}
	return "bitcoin:" + b.address + "?" + encodeQueryParams(params), nil
}

// String returns the BIP-21 URI or empty string if invalid.
func (b *BTC) String() string { p, _ := b.Payload(); return p }

// Ethereum builds an EIP-681 Ethereum payment QR payload (ethereum:<address>[?amount=...]).
type Ethereum struct {
	address   string
	amount    string
	hasAmount bool
	err       error
}

// NewEthereum creates an Ethereum payload builder without an amount.
func NewEthereum(address string) *Ethereum {
	trimmed := strings.TrimSpace(address)
	e := &Ethereum{address: trimmed}
	if trimmed == "" {
		e.err = wrapDataTypeErr("Ethereum", "Ethereum address must be a non-empty string")
	}
	return e
}

// NewEthereumWithAmount creates an Ethereum payload builder with a validated amount.
func NewEthereumWithAmount(address string, amount any) *Ethereum {
	return NewEthereum(address).Amount(amount)
}

// Amount sets and validates the Ethereum transaction amount.
func (e *Ethereum) Amount(amount any) *Ethereum {
	cp := *e
	if cp.err != nil {
		return &cp
	}
	amtStr, err := formatPaymentAmount("Ethereum", amount, true)
	if err != nil {
		cp.err = err
		return &cp
	}
	if !isValidEthAmount(amtStr) {
		cp.err = wrapDataTypeErr("Ethereum", fmt.Sprintf("Ethereum amount must be a valid, non-negative numeric string without scientific notation. Provided value: %s", amtStr))
		return &cp
	}
	cp.amount = amtStr
	cp.hasAmount = true
	return &cp
}

// Payload encodes the EIP-681 URI or returns a validation error.
func (e *Ethereum) Payload() (string, error) {
	if e.err != nil {
		return "", e.err
	}
	if !e.hasAmount {
		return "ethereum:" + e.address, nil
	}
	return "ethereum:" + e.address + "?" + encodeQueryParams([][2]string{{"amount", e.amount}}), nil
}

// String returns the EIP-681 URI or empty string if invalid.
func (e *Ethereum) String() string { p, _ := e.Payload(); return p }

func formatPaymentAmount(dataType string, amount any, expandSmallFloat bool) (string, error) {
	switch v := amount.(type) {
	case string:
		return v, nil
	case int:
		return strconv.Itoa(v), nil
	case int64:
		return strconv.FormatInt(v, 10), nil
	case uint:
		return strconv.FormatUint(uint64(v), 10), nil
	case uint64:
		return strconv.FormatUint(v, 10), nil
	case float64:
		return formatFloatAmount(dataType, v, expandSmallFloat)
	case float32:
		return formatFloatAmount(dataType, float64(v), expandSmallFloat)
	default:
		return "", wrapDataTypeErr(dataType, fmt.Sprintf("unsupported amount type %T", amount))
	}
}

func formatFloatAmount(dataType string, f float64, expandSmallFloat bool) (string, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return "", wrapDataTypeErr(dataType, fmt.Sprintf("%s amount must be finite, got %v", dataType, f))
	}
	if f < 0 {
		return strconv.FormatFloat(f, 'f', -1, 64), nil
	}
	if expandSmallFloat {
		s := strconv.FormatFloat(f, 'g', -1, 64)
		if strings.ContainsAny(s, "eE") {
			fixed := strings.TrimRight(fmt.Sprintf("%.18f", f), "0")
			fixed = strings.TrimRight(fixed, ".")
			if fixed == "" {
				return "0", nil
			}
			return fixed, nil
		}
		return s, nil
	}
	return strconv.FormatFloat(f, 'f', -1, 64), nil
}

func isPlainNonNegDecimal(s string) bool {
	intPart, fracPart, hasDot := strings.Cut(s, ".")
	if intPart == "" || !isASCIIDigits(intPart) {
		return false
	}
	if hasDot {
		return fracPart != "" && isASCIIDigits(fracPart)
	}
	return true
}

func isValidEthAmount(s string) bool {
	intPart, fracPart, hasDot := strings.Cut(s, ".")
	intOK := intPart == "0" || (intPart != "" && !strings.HasPrefix(intPart, "0") && isASCIIDigits(intPart))
	if !intOK {
		return false
	}
	if hasDot {
		return fracPart != "" && isASCIIDigits(fracPart)
	}
	return true
}

func isASCIIDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
