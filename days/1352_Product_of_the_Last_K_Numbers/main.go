package main

type ProductOfNumbers struct {
    // prefix multiplication reset to just []int{} when a zero shows up.
    prefix []int;
}


func Constructor() ProductOfNumbers {
    result := ProductOfNumbers{
        prefix: []int{1},
    };
    return result;
}


func (this *ProductOfNumbers) Add(num int)  {
    if num == 0 {
        this.prefix = this.prefix[:1];
    } else {
        this.prefix = append(this.prefix, this.prefix[len(this.prefix)-1] * num);
    }
}


func (this *ProductOfNumbers) GetProduct(k int) int {
    if k >= len(this.prefix) {
        return 0;
    } else {
        return this.prefix[len(this.prefix)-1] / this.prefix[len(this.prefix)-1-k];
    }
}


/**
 * Your ProductOfNumbers object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Add(num);
 * param_2 := obj.GetProduct(k);
 */
