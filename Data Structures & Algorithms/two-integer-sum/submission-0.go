func twoSum(nums []int, target int) []int {
    mapper:= make(map[int]int)
	for i:=0;i<len(nums);i++ {
		toFind:= target-nums[i]
		
		if value,exists:=mapper[toFind]; exists {
			return []int{value,i}
		}
		mapper[nums[i]]=i
	}
	return nil
}
