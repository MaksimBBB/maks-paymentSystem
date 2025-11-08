package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	MinAmount float64 = 10.00
	MaxAmount float64 = 50000.00
)

type PaymentResult struct {
	Success    bool
	Message    string
	Amount     float64
	Commission float64
	Total      float64
	MethodName string
}

type PaymentMethod interface {
	Name() string
	Process(amount float64) (PaymentResult, error)
}

var (
	cardAccounts = map[string]float64{
		"card_1234": 1000.00,
	}
	paypalAccounts = map[string]float64{
		"pp_user_a": 2000.00,
	}
	bankAccounts = map[string]float64{
		"bank_acc_1": 10000.00,
	}
)

const (
	DefaultCardID   = "card_1234"
	DefaultPayPalID = "pp_user_a"
	DefaultBankID   = "bank_acc_1"
)

type CardPayment struct{}

func (c CardPayment) Name() string { return "Кредитна картка" }
func (c CardPayment) Process(amount float64) (PaymentResult, error) {
	const feePercent = 0.015
	if amount < MinAmount || amount > MaxAmount {
		return PaymentResult{}, fmt.Errorf("сума %.2f не в межах (%.2f - %.2f)", amount, MinAmount, MaxAmount)
	}
	balance := cardAccounts[DefaultCardID]
	commission := roundTo2(amount * feePercent)
	total := roundTo2(amount + commission)
	if balance < total {
		return PaymentResult{}, fmt.Errorf("недостатньо коштів (баланс: %.2f, потрібно: %.2f)", balance, total)
	}
	cardAccounts[DefaultCardID] = roundTo2(balance - total)
	return PaymentResult{true, "Платіж успішно оброблено!", amount, commission, total, c.Name()}, nil
}

type PayPalPayment struct{}

func (p PayPalPayment) Name() string {
	return "PayPal"
}
func (p PayPalPayment) Process(amount float64) (PaymentResult, error) {
	const feePercent = 0.035
	if amount < MinAmount || amount > MaxAmount {
		return PaymentResult{}, fmt.Errorf("сума %.2f не в межах (%.2f - %.2f)", amount, MinAmount, MaxAmount)
	}
	balance := paypalAccounts[DefaultPayPalID]
	commission := roundTo2(amount * feePercent)
	total := roundTo2(amount + commission)
	if balance < total {
		return PaymentResult{}, fmt.Errorf("недостатньо коштів (баланс: %.2f, потрібно: %.2f)", balance, total)
	}
	paypalAccounts[DefaultPayPalID] = roundTo2(balance - total)
	return PaymentResult{true, "Платіж успішно оброблено!", amount, commission, total, p.Name()}, nil
}

type CashPayment struct{}

func (c CashPayment) Name() string {
	return "Готівка"
}
func (c CashPayment) Process(amount float64) (PaymentResult, error) {
	if amount < MinAmount || amount > MaxAmount {
		return PaymentResult{}, fmt.Errorf("сума %.2f не в межах (%.2f - %.2f)", amount, MinAmount, MaxAmount)
	}
	commission := 0.0
	total := roundTo2(amount)
	return PaymentResult{true, "Готівковий платіж прийнято!", amount, commission, total, c.Name()}, nil
}

type BankTransferPayment struct{}

func (b BankTransferPayment) Name() string { return "Банківський переказ" }
func (b BankTransferPayment) Process(amount float64) (PaymentResult, error) {
	const feePercent = 0.02
	if amount < MinAmount || amount > MaxAmount {
		return PaymentResult{}, fmt.Errorf("сума %.2f не в межах (%.2f - %.2f)", amount, MinAmount, MaxAmount)
	}
	balance := bankAccounts[DefaultBankID]
	commission := roundTo2(amount * feePercent)
	total := roundTo2(amount + commission)
	if balance < total {
		return PaymentResult{}, fmt.Errorf("недостатньо коштів (баланс: %.2f, потрібно: %.2f)", balance, total)
	}
	bankAccounts[DefaultBankID] = roundTo2(balance - total)
	return PaymentResult{true, "Платіж банківським переказом успішно оброблено!", amount, commission, total, b.Name()}, nil
}

func roundTo2(v float64) float64 {
	return float64(int64(v*100+0.5)) / 100.0
}

func printReport(r PaymentResult) {
	fmt.Println()
	switch r.MethodName {
	case "PayPal":
		fmt.Println("💳 PayPal")
	case "Кредитна картка":
		fmt.Println("💳 Кредитна картка")
	case "Готівка":
		fmt.Println("💵 Готівка")
	case "Банківський переказ":
		fmt.Println("🏦 Банківський переказ")
	default:
		fmt.Println("💳 Метод оплати:", r.MethodName)
	}
	if r.Success {
		fmt.Println("✅", r.Message)
	} else {
		fmt.Println("❌", r.Message)
	}
	fmt.Printf("💰 Сума: %.2f грн\n", r.Amount)
	fmt.Printf("💸 Комісія: %.2f грн\n", r.Commission)
	fmt.Printf("📊 До списання: %.2f грн\n", r.Total)
	fmt.Println()
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	amount := 500.00

	fmt.Println(`
██████   █████  ██    ██ ███    ███ ███████ ███    ██ ████████     ███████ ██    ██ ███████ ████████ ███████ ███    ███ 
██   ██ ██   ██  ██  ██  ████  ████ ██      ████   ██    ██        ██       ██  ██  ██         ██    ██      ████  ████ 
██████  ███████   ████   ██ ████ ██ █████   ██ ██  ██    ██        ███████   ████   ███████    ██    █████   ██ ████ ██ 
██      ██   ██    ██    ██  ██  ██ ██      ██  ██ ██    ██             ██    ██         ██    ██    ██      ██  ██  ██ 
██      ██   ██    ██    ██      ██ ███████ ██   ████    ██        ███████    ██    ███████    ██    ███████ ██      ██`)
	fmt.Println()
	fmt.Println("Доступні методи оплати:")
	fmt.Println("1. 💳 Кредитна картка")
	fmt.Println("2. 💳 PayPal")
	fmt.Println("3. 💵 Готівка")
	fmt.Println("4. 🏦 Банківський переказ")
	fmt.Println()

	fmt.Print("Оберіть метод оплати (1-4): ")
	choiceStr, _ := reader.ReadString('\n')
	choiceStr = strings.TrimSpace(choiceStr)
	choice, err := strconv.Atoi(choiceStr)
	if err != nil || choice < 1 || choice > 4 {
		fmt.Println("Невірний вибір. Завершення програми.")
		return
	}

	fmt.Printf("\nОбробляємо платіж на суму %.2f грн...\n", amount)

	var method PaymentMethod
	switch choice {
	case 1:
		method = CardPayment{}
	case 2:
		method = PayPalPayment{}
	case 3:
		method = CashPayment{}
	case 4:
		method = BankTransferPayment{}
	}

	result, err := method.Process(amount)
	if err != nil {
		printReport(PaymentResult{
			Success:    false,
			Message:    err.Error(),
			Amount:     amount,
			MethodName: method.Name(),
		})
		fmt.Println("Платіж не виконано.")
		return
	}

	printReport(result)
	fmt.Println(`
 ██████   ██████   ██████  ██████  ██████  ██    ██ ███████ ██ 
██       ██    ██ ██    ██ ██   ██ ██   ██  ██  ██  ██      ██ 
██   ███ ██    ██ ██    ██ ██   ██ ██████    ████   █████   ██ 
██    ██ ██    ██ ██    ██ ██   ██ ██   ██    ██    ██         
 ██████   ██████   ██████  ██████  ██████     ██    ███████ ██ `)
}
