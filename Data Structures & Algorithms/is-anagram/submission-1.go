import "slices"
func isAnagram(s string, t string) bool {
	if s==t{ return true }
	if len(s)!=len(t) {return false}
	s1:=[]byte(s)
	t1:=[]byte(t)

	slices.Sort(s1)
	slices.Sort(t1)

	return string(s1)==string(t1)

}
