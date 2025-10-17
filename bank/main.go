package main

import (
	"fmt"
	"time"
)

type wallet struct {
	id            int
	name          string
	balance       float64
	lastOperation string
}

func (w *wallet) print() {
	fmt.Printf("%s %.2f %s\n", w.name, w.balance, w.lastOperation)
}

func (w *wallet) processCashOut(wasteAmount float64) {
	w.balance -= wasteAmount
	w.lastOperation = time.Now().Format("2006-01-02 15:04:05")
}

func (w *wallet) processCashIn(depositAmount float64) {
	w.balance += depositAmount
	w.lastOperation = time.Now().Format("2006-01-02 15:04:05")
}

func main() {
	wallet := wallet{
		id:            1,
		name:          "Alfred",
		balance:       1000,
		lastOperation: time.Now().Format("2006-01-02 15:04:05"),
	}

	wallet.print()
	time.Sleep(2 * time.Second)
	wallet.processCashOut(500)
	wallet.print()
	time.Sleep(2 * time.Second)
	wallet.processCashIn(5000)
	wallet.print()

}
