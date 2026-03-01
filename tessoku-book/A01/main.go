package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

var sc = bufio.NewScanner(os.Stdin)

func init() {
	const maxBuffSiza = 10 * 1024 * 1024
	sc.Buffer(make([]byte, 4096), maxBuffSiza)
	sc.Split(bufio.ScanWords)
}

func nextInt() int {
	sc.Scan()
	i, err := strconv.Atoi(sc.Text())
	if err != nil {
		panic(err)
	}
	return i
}

func main () {
	// 入力値の受け取り。同ディレクトリのin.txtを読み取り
	N := nextInt()

	// 製薬のバリデーション
	if N < 1 || N > 100 {
		panic(fmt.Sprintf("制約エラー： Nの値が不正です(N=%d)", N))
	}

	// 処理
	area := N * N
	
	fmt.Println(area)
}