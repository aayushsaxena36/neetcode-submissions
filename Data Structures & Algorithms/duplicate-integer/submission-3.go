
func hasDuplicate(nums []int) bool {
	// set := make(map[int]struct{},len(nums))
	sort.Ints(nums)
	for i:=0;i<len(nums)-1;i++ {
		// if _,exists:= set[value]; exists{
		// 	return true
		// }
		// set[value]=struct{}{}
		if nums[i]==nums[i+1] {return true}
	}
    return false
}
