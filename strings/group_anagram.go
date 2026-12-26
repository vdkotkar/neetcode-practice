func groupAnagrams(strs []string) [][]string {
    // Fixed-size array [26]int is comparable and can be used directly as a map key
    anagramMap := make(map[[26]int][]string)

    for _, s := range strs {
        var count [26]int
        for i := 0; i < len(s); i++ {
            count[s[i]-'a']++
        }
        anagramMap[count] = append(anagramMap[count], s)
    }

    result := make([][]string, 0, len(anagramMap))
    for _, group := range anagramMap {
        result = append(result, group)
    }

    return result
}
