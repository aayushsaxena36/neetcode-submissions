func hasDuplicate(nums []int) bool {
	set := make(map[int]struct{},len(nums))
	for _,value:=range nums {
		if value,exists:= set[value]; exists{
			fmt.Println(value)
			return true
		}
		set[value]=struct{}{}
	}
    return false
}
