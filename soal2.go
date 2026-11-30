package main
import "fmt"
func main() {
    var n, m, i, j, anggota, max, total int
    fmt.Scan(&m, &n)
    max = -1
    anggota = 0
    for i = 1; i <= m; i++ {
        total = 0
        for j = 0; j < n; j++ {
            var commit int
            fmt.Scan(&commit)
            total = total + commit
        }
        if total > max {
            max = total
            anggota = i
        }
    }
    fmt.Println(anggota, max)
}
