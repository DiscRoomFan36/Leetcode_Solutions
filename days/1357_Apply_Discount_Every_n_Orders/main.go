package main

type Cashier struct {
    product_to_price map[int]int;
    discount int;
    discount_rate int;

    customers_served int;    
}


func Constructor(n int, discount int, products []int, prices []int) Cashier {
    result := Cashier{
        product_to_price: make(map[int]int),
        discount:         discount,
        discount_rate:    n,

        customers_served: 0,
    };

    for i := range products {
        product, price := products[i], prices[i];
        result.product_to_price[product] = price;
    }

    return result;
}


func (this *Cashier) GetBill(products []int, amounts []int) float64 {
    cost := 0;
    for i := range products {
        product, amount := products[i], amounts[i];

        cost += this.product_to_price[product] * amount;
    }

    bill := float64(cost);
    this.customers_served += 1;
    if this.customers_served % this.discount_rate == 0 {
        bill *= (100 - float64(this.discount)) / 100;
    }
    return bill;
}


/**
 * Your Cashier object will be instantiated and called as such:
 * obj := Constructor(n, discount, products, prices);
 * param_1 := obj.GetBill(product,amount);
 */
