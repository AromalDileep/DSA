func firstMatchingIndex(s string) int {
    n := len(s)

    for i := range n{
        if s[i] == s[n -i - 1]{
            return i
        }
    }
    return -1
}