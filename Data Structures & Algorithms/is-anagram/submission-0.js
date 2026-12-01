class Solution {
    /**
     * @param {string} s
     * @param {string} t
     * @return {boolean}
     */
    isAnagram(s, t) {
        if(s===t) return true
        if(s.length!=t.length) return false
        // for(const i=0;i<s.length;i++) {
        //     if(map1[s[i]]) {
        //         map1[s[i]]=map1[s[i]]++
        //     } else {
        //         map1[s[i]]=1
        //     }
        // }

        //         const map2={}
        // for(const i=0;i<t.length;i++) {
        //     if(map2[t[i]]) {
        //         map2[t[i]]=map2[t[i]]++
        //     } else {
        //         map2[t[i]]=1
        //     }
        // }

        const s1=s.split('').sort().join('')
        console.log(s1)
        const t1=t.split('').sort().join('')
        console.log(t1)
        if(s1!==t1) return false
        return true

    }
}
