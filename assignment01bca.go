package assignment01bca

import (
	"crypto/sha256"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	reset   = "\033[0m"
	bold     = "\033[1m"
	cyan    = "\033[96m"
	green   = "\033[92m"
	red     = "\033[91m"
	yellow  = "\033[93m"
	magenta = "\033[95m"
	dim     = "\033[2m"
)

func colorize(color, s string) string { return color + s + reset }
func label(s string) string           { return colorize(yellow+bold, s) }
func hashStr(s string) string         { return colorize(dim+cyan, s) }

type Block struct {
	Transaction  string
	Nonce        int
	PreviousHash string
	CurrentHash  string
	Index        int
	Timestamp    string
}

// Blockchain holds the ordered chain of blocks.
type Blockchain struct {
	Blocks []*Block
}

// NewBlock
func (bc *Blockchain) NewBlock(transaction string, nonce int, previousHash string) *Block {
	index := len(bc.Blocks)
	timestamp := time.Now().Format(time.RFC3339Nano)

	//transaction + nonce + previousHash + index + timestamp
	rawData := transaction + strconv.Itoa(nonce) + previousHash + strconv.Itoa(index) + timestamp
	hash := CalculateHash(rawData)

	b := &Block{
		Transaction:  transaction,
		Nonce:        nonce,
		PreviousHash: previousHash,
		CurrentHash:  hash,
		Index:        index,
		Timestamp:    timestamp,
	}
	bc.Blocks = append(bc.Blocks, b)
	return b
}

func (bc *Blockchain) ListBlocks() {
	width := 72
	hline := strings.Repeat("─", width-2)

	// Header
	fmt.Println(colorize(cyan+bold, "╔"+hline+"╗"))
	title := fmt.Sprintf("  🔗 Blockchain  (%d blocks)", len(bc.Blocks))
	fmt.Printf(colorize(cyan+bold, "║")+" %-*s "+colorize(cyan+bold, "║\n"), width-4, title)
	fmt.Println(colorize(cyan+bold, "╚"+hline+"╝"))

	for i, b := range bc.Blocks {
		// Block title bar
		var blockLabel string
		if b.Index == 0 {
			blockLabel = fmt.Sprintf(" Block #%d  ✦ Genesis ", b.Index)
		} else {
			blockLabel = fmt.Sprintf(" Block #%d ", b.Index)
		}
		rightPad := width - 2 - len(blockLabel)
		fmt.Println(colorize(magenta, "┌─"+blockLabel+strings.Repeat("─", rightPad)+"┐"))

		// Rows
		printRow := func(lbl, val string) {
			line := fmt.Sprintf("  %s  %s", label(lbl), val)
			fmt.Println(colorize(magenta, "│") + line)
		}

		printHashRow := func(lbl, val string) {
			fmt.Println(colorize(magenta, "│") + fmt.Sprintf("  %s  %s", label(lbl), hashStr(val)))
		}

		printRow("Transaction  :", colorize(bold, b.Transaction))
		printRow("Nonce        :", strconv.Itoa(b.Nonce))
		printRow("Timestamp    :", b.Timestamp)
		printHashRow("PreviousHash :", b.PreviousHash)
		printHashRow("CurrentHash  :", b.CurrentHash)

		fmt.Println(colorize(magenta, "└"+strings.Repeat("─", width-2)+"┘"))

		if i < len(bc.Blocks)-1 {
			fmt.Println(colorize(dim, "                                    │"))
			fmt.Println(colorize(dim, "                                    ▼"))
		}
	}
	fmt.Println()
}

//No hash recalculation
func (bc *Blockchain) ChangeBlock(index int, newTransaction string) {
	if index < 0 || index >= len(bc.Blocks) {
		fmt.Println(colorize(red+bold, "  ✖  ChangeBlock ERROR: index out of range"))
		return
	}
	old := bc.Blocks[index].Transaction
	bc.Blocks[index].Transaction = newTransaction
	fmt.Println(colorize(red+bold, "  ⚠  Block #"+strconv.Itoa(index)+" has been tampered!"))
	fmt.Printf("     %s %s\n", label("Old:"), colorize(green, old))
	fmt.Printf("     %s %s\n", label("New:"), colorize(red, newTransaction))
}

// VerifyChain
func (bc *Blockchain) VerifyChain() bool {
	width := 72
	hline := strings.Repeat("─", width-2)
	fmt.Println(colorize(cyan+bold, "\n┌─ Verifying Blockchain Integrity "+strings.Repeat("─", width-36)+"┐"))
	valid := true

	for i, b := range bc.Blocks {
		rawData := b.Transaction + strconv.Itoa(b.Nonce) + b.PreviousHash +
			strconv.Itoa(b.Index) + b.Timestamp
		expectedHash := CalculateHash(rawData)

		if b.CurrentHash != expectedHash {
			fmt.Println(colorize(red+bold, "│  ✖  Block #"+strconv.Itoa(i)+": hash mismatch!"))
			fmt.Printf("│     %s %s\n", label("Stored  :"), hashStr(b.CurrentHash))
			fmt.Printf("│     %s %s\n", label("Expected:"), hashStr(expectedHash))
			valid = false
		} else {
			fmt.Println(colorize(green, "│  ✔  Block #"+strconv.Itoa(i)+": hash OK"))
		}

		if i > 0 {
			prevHash := bc.Blocks[i-1].CurrentHash
			if b.PreviousHash != prevHash {
				fmt.Println(colorize(red+bold, "│  ✖  Block #"+strconv.Itoa(i)+": broken chain link!"))
				valid = false
			}
		}
	}

	fmt.Println(colorize(cyan+bold, "├"+hline+"┤"))
	if valid {
		fmt.Println(colorize(green+bold, "│  ✅  Blockchain is VALID — all blocks are intact."))
	} else {
		fmt.Println(colorize(red+bold, "│  🚨  Blockchain is INVALID — tampering detected!"))
	}
	fmt.Println(colorize(cyan+bold, "└"+hline+"┘"))
	return valid
}

func CalculateHash(stringToHash string) string {
	hash := sha256.Sum256([]byte(stringToHash))
	return fmt.Sprintf("%x", hash)
}
