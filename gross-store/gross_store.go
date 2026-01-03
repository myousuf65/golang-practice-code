package gross

// Units stores the Gross Store unit measurements.
func Units() map[string]int {
	var mp map[string]int = map[string]int{
        "quarter_of_a_dozen" : 3,
     	"half_of_a_dozen" : 6,
        "dozen" : 12,
        "small_gross" : 120,
        "gross" : 144,
		"great_gross" : 1728,
    }
    return mp
	panic("Please implement the Units() function")
}

// NewBill creates a new bill.
func NewBill() map[string]int {
    return make(map[string]int)
}

// AddItem adds an item to customer bill.
func AddItem(bill, units map[string]int, item, unit string) bool {
    
    // check if unit exists
    val, ok := units[unit]
    if(ok){

        // check if item exists in bill
        _val, _ok := bill[item]
        if (_ok) {
            bill[item] = _val + val
        }else{
            bill[item] = val
        }
        
        // item add success 
        return true
    }else{

        // item add failure
        return false
    }
}

// RemoveItem removes an item from customer bill.
func RemoveItem(bill, units map[string]int, item, unit string) bool {
    
	// check if unit exists
    val, ok := units[unit]
    if(!ok){
		return false 
	}


	// check if item exists in bill
	qty, _ok := bill[item]
	if (!_ok) {
		return false 
	}

	// item exist and remove it
	if qty < val {
		return false
	}

	if qty == val {
		delete(bill, item)
		return true
	}else{
		bill[item] = qty - val
	}

	return true
}

// GetItem returns the quantity of an item that the customer has in his/her bill.
func GetItem(bill map[string]int, item string) (int, bool) {

	qty, ok := bill[item]
	if(!ok){
		return 0, false
	}else{
		return qty, true
	}
	panic("Please implement the GetItem() function")
}
