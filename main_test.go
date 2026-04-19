package main

func ExampleMonthlyPayment() {
	p := Product{
		ID:     7291,
		Name:   "Xiaomi Redmi Note 14",
		Price:  2499000,
		Months: 12,
	}

	printProduct(p)

	// Output:
	// Alif Shop
	// =====
	// ID: 7291
	// Товар: Xiaomi Redmi Note 14
	// Цена: 2499000 сум
	// Рассрочка: 12 месяцев
	// В месяц: 208250 сум
	// fix pr
}
