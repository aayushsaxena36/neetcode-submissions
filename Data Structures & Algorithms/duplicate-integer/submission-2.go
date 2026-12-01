func hasDuplicate(nums []int) bool {
	set := make(map[int]struct{},len(nums))
	for _,value:=range nums {
		if _,exists:= set[value]; exists{
			return true
		}
		set[value]=struct{}{}
	}
    return false
}
