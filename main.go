package main

import (
	"fmt"
	"strings"

	"assignment01bca_1607/assignment01bca"
)

const (
	reset   = "\033[0m"
	bold    = "\033[1m"
	cyan    = "\033[96m"
	yellow  = "\033[93m"
	magenta = "\033[95m"
)

func section(title string) {
	line := strings.Repeat("─", 72)
	fmt.Printf("\n%s%s┌─ %s %s%s\n", bold, cyan, title, strings.Repeat("─", 68-len(title)), reset)
	_ = line
}

func main() {
	// ── Banner ──────────────────────────────────────────────────────────
	fmt.Println()
	fmt.Println(bold + cyan + "  ╔══════════════════════════════════════════════════════════════════╗" + reset)
	fmt.Println(bold + cyan + "  ║" + reset + bold + "         ⛓  Assignment 1 — Simple Blockchain in Go  ⛓         " + bold + cyan + "║" + reset)
	fmt.Println(bold + cyan + "  ║" + reset + "                      Roll No: " + bold + yellow + "1607" + reset + "                              " + bold + cyan + "║" + reset)
	fmt.Println(bold + cyan + "  ╚══════════════════════════════════════════════════════════════════╝" + reset)
	fmt.Println()

	// ── Step 1: Build the blockchain ────────────────────────────────────
	bc := &assignment01bca.Blockchain{}

	// Genesis block  — Transaction = "Genesis Block - 1607", Nonce = 1+6+0+7 = 14
	bc.NewBlock("Genesis Block - 1607", 14, "0")
	// Block 1 — last 3 digits of roll no (607) included per custom requirement
	bc.NewBlock("Alice sends 607 coins to Bob", 42, bc.Blocks[0].CurrentHash)
	// Block 2
	bc.NewBlock("Bob sends 50 coins to Charlie", 7, bc.Blocks[1].CurrentHash)

	// ── Step 2: Print the chain ──────────────────────────────────────────
	fmt.Println(bold + magenta + "\n  ▶  Blockchain after creation" + reset)
	bc.ListBlocks()

	// ── Step 3: Verify (should pass) ────────────────────────────────────
	bc.VerifyChain()

	// ── Step 4: Tamper ──────────────────────────────────────────────────
	fmt.Println(bold + "\n  ⚠️  Tampering with Block #1..." + reset)
	bc.ChangeBlock(1, "Eve sends 607 coins to herself (TAMPERED)")

	fmt.Println(bold + magenta + "\n  ▶  Blockchain after tampering" + reset)
	bc.ListBlocks()

	// ── Step 5: Verify (should fail) ────────────────────────────────────
	bc.VerifyChain()

	fmt.Println()
}
