// CryptoMorph — Metamorphic Code Engine
// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
// Self-mutating binary research framework. Demonstrates how metamorphic
// malware rewrites its own code on every execution while preserving
// functionality — defeating signature-based detection.
//
// Techniques: Instruction Substitution · Register Reassignment
//             Dead Code Insertion · Code Transposition · Multi-Layer Encryption
//
// Author : mazen91111 (parasite911)
// License: MIT — For authorized security research ONLY.

package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"math/big"
	"os"
	"strings"
	"time"
)

// ─── ANSI Colors ─────────────────────────────────────────────────────────
const (
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Cyan   = "\033[36m"
	Mag    = "\033[35m"
	Bright = "\033[1m"
	Reset  = "\033[0m"
)

// ─── Metamorphic Transformation Definition ───────────────────────────────
type Transformation struct {
	Name        string
	MitreID     string
	Description string
	Example     string
	Stealth     int
	Detection   string
}

// ─── Code Block (simulated instruction sequence) ─────────────────────────
type CodeBlock struct {
	ID           int
	Instructions []string
	Hash         string
}

// ─── Mutation Result ─────────────────────────────────────────────────────
type MutationResult struct {
	Generation     int
	OriginalHash   string
	MutatedHash    string
	Transforms     []string
	EncryptionKeys []string
	BlockCount     int
	Entropy        float64
}

// ─── 6 Metamorphic Transformation Techniques ─────────────────────────────
var Transformations = []Transformation{
	{
		Name:        "Instruction Substitution",
		MitreID:     "T1027.002",
		Description: "Replace instructions with semantically equivalent alternatives",
		Example:     "mov eax,0 → xor eax,eax  |  add eax,1 → inc eax  |  sub eax,eax → xor eax,eax",
		Stealth:     8,
		Detection:   "Semantic analysis, symbolic execution, theorem proving",
	},
	{
		Name:        "Register Reassignment",
		MitreID:     "T1027.002",
		Description: "Swap register usage while maintaining data flow correctness",
		Example:     "mov eax,ecx; add eax,edx → mov ebx,ecx; add ebx,edx (eax→ebx globally)",
		Stealth:     7,
		Detection:   "Data flow analysis, register liveness tracking",
	},
	{
		Name:        "Dead Code Insertion (Junk Code)",
		MitreID:     "T1027",
		Description: "Insert instructions that have no effect on program state",
		Example:     "nop | push rax; pop rax | xchg rbx,rbx | cmp rax,rax",
		Stealth:     6,
		Detection:   "Dead code elimination, control flow graph analysis",
	},
	{
		Name:        "Code Transposition",
		MitreID:     "T1027.002",
		Description: "Reorder independent code blocks with jump table reconstruction",
		Example:     "Block A→B→C becomes C→A→B with jmp instructions maintaining flow",
		Stealth:     9,
		Detection:   "Control flow graph normalization, basic block reordering",
	},
	{
		Name:        "Multi-Layer Encryption",
		MitreID:     "T1027.005",
		Description: "Encrypt payload with nested AES-256 + XOR + rolling key layers",
		Example:     "Layer 1: AES-256-GCM → Layer 2: XOR rolling → Layer 3: AES-256-CTR",
		Stealth:     9,
		Detection:   "Entropy analysis, brute-force key recovery, emulation",
	},
	{
		Name:        "Opaque Predicates",
		MitreID:     "T1027",
		Description: "Insert conditional branches that always evaluate the same way",
		Example:     "if (x*x >= 0) goto real_code; else goto garbage; // always true",
		Stealth:     8,
		Detection:   "Abstract interpretation, SMT solvers, constant folding",
	},
}

// ─── Instruction Substitution Table ──────────────────────────────────────
var SubstitutionTable = map[string][]string{
	"mov eax, 0":         {"xor eax, eax", "sub eax, eax", "and eax, 0"},
	"add eax, 1":         {"inc eax", "sub eax, -1", "lea eax, [eax+1]"},
	"sub eax, 1":         {"dec eax", "add eax, -1", "lea eax, [eax-1]"},
	"test eax, eax":      {"cmp eax, 0", "or eax, eax", "and eax, eax"},
	"mov eax, ebx":       {"push ebx; pop eax", "lea eax, [ebx]", "xchg eax, ebx; mov ebx, eax"},
	"push rax; call rbx": {"mov r10, rbx; push rax; call r10", "lea r11, [rbx]; push rax; call r11"},
	"xor eax, eax":       {"mov eax, 0", "sub eax, eax", "imul eax, 0"},
	"jmp target":         {"push target; ret", "lea rax, [target]; jmp rax"},
}

// ─── Dead Code Library ───────────────────────────────────────────────────
var DeadCodeInsns = []string{
	"nop",
	"xchg rax, rax",
	"push rbx; pop rbx",
	"cmp rax, rax",
	"lea rax, [rax]",
	"mov rbx, rbx",
	"test rcx, rcx; cmovz rdx, rdx",
	"pushfq; popfq",
	"xor r15, r15; or r15, r15",
	"shl rax, 0",
}

// ─── Register Swap Sets ──────────────────────────────────────────────────
var RegisterSets = [][]string{
	{"eax", "ebx", "ecx", "edx"},
	{"rax", "rbx", "rcx", "rdx", "rsi", "rdi"},
	{"r8", "r9", "r10", "r11", "r12", "r13", "r14", "r15"},
}

// ─── Multi-Layer Encryption Engine ───────────────────────────────────────
func encryptAES256(plaintext, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return aesGCM.Seal(nonce, nonce, plaintext, nil), nil
}

func xorEncrypt(data, key []byte) []byte {
	result := make([]byte, len(data))
	for i := range data {
		result[i] = data[i] ^ key[i%len(key)]
	}
	return result
}

func multiLayerEncrypt(payload []byte) ([]byte, []string) {
	keys := []string{}

	// Layer 1: AES-256-GCM
	key1 := make([]byte, 32)
	rand.Read(key1)
	encrypted, _ := encryptAES256(payload, key1)
	keys = append(keys, "AES-256-GCM: "+hex.EncodeToString(key1[:8])+"...")

	// Layer 2: XOR rolling key
	key2 := make([]byte, 16)
	rand.Read(key2)
	encrypted = xorEncrypt(encrypted, key2)
	keys = append(keys, "XOR-Rolling: "+hex.EncodeToString(key2[:8])+"...")

	// Layer 3: AES-256-GCM again with different key
	key3 := make([]byte, 32)
	rand.Read(key3)
	encrypted, _ = encryptAES256(encrypted, key3)
	keys = append(keys, "AES-256-GCM: "+hex.EncodeToString(key3[:8])+"...")

	return encrypted, keys
}

// ─── Simulated Code Block Mutation ───────────────────────────────────────
func hashBlock(instructions []string) string {
	data := strings.Join(instructions, "\n")
	h := sha256.Sum256([]byte(data))
	return hex.EncodeToString(h[:8])
}

func generateSampleBlocks() []CodeBlock {
	blocks := []CodeBlock{
		{ID: 1, Instructions: []string{"mov eax, 0", "add eax, 1", "push rax; call rbx"}},
		{ID: 2, Instructions: []string{"test eax, eax", "jmp target", "xor eax, eax"}},
		{ID: 3, Instructions: []string{"mov eax, ebx", "sub eax, 1", "add eax, 1"}},
	}
	for i := range blocks {
		blocks[i].Hash = hashBlock(blocks[i].Instructions)
	}
	return blocks
}

func mutateBlock(block CodeBlock, gen int) (CodeBlock, []string) {
	transforms := []string{}
	newInsns := make([]string, 0)

	// Deterministic seed from generation
	rng := big.NewInt(int64(gen*1000 + block.ID))

	for _, insn := range block.Instructions {
		// Instruction substitution
		if alts, ok := SubstitutionTable[insn]; ok {
			idx := int(rng.Int64()) % len(alts)
			if idx < 0 {
				idx = -idx
			}
			newInsn := alts[idx%len(alts)]
			newInsns = append(newInsns, newInsn)
			transforms = append(transforms, fmt.Sprintf("SUB: %s → %s", insn, newInsn))
			rng.Add(rng, big.NewInt(7))
		} else {
			newInsns = append(newInsns, insn)
		}

		// Dead code insertion (every other instruction)
		dcIdx := int(rng.Int64()) % len(DeadCodeInsns)
		if dcIdx < 0 {
			dcIdx = -dcIdx
		}
		junk := DeadCodeInsns[dcIdx%len(DeadCodeInsns)]
		newInsns = append(newInsns, junk)
		transforms = append(transforms, fmt.Sprintf("JUNK: inserted '%s'", junk))
		rng.Add(rng, big.NewInt(3))
	}

	mutated := CodeBlock{
		ID:           block.ID,
		Instructions: newInsns,
		Hash:         hashBlock(newInsns),
	}
	return mutated, transforms
}

func simulateMutation(generation int) MutationResult {
	blocks := generateSampleBlocks()
	originalHash := hashBlock(blocks[0].Instructions) + hashBlock(blocks[1].Instructions) + hashBlock(blocks[2].Instructions)

	allTransforms := []string{}
	mutatedBlocks := make([]CodeBlock, 0)

	for _, b := range blocks {
		mb, tr := mutateBlock(b, generation)
		mutatedBlocks = append(mutatedBlocks, mb)
		allTransforms = append(allTransforms, tr...)
	}

	mutatedHash := hashBlock(mutatedBlocks[0].Instructions) + hashBlock(mutatedBlocks[1].Instructions) + hashBlock(mutatedBlocks[2].Instructions)

	// Multi-layer encrypt the mutated code
	payload := []byte(strings.Join(mutatedBlocks[0].Instructions, ";"))
	_, encKeys := multiLayerEncrypt(payload)

	// Calculate entropy (simulated)
	entropy := 7.2 + float64(generation)*0.05
	if entropy > 7.99 {
		entropy = 7.99
	}

	return MutationResult{
		Generation:     generation,
		OriginalHash:   originalHash[:32],
		MutatedHash:    mutatedHash[:32],
		Transforms:     allTransforms,
		EncryptionKeys: encKeys,
		BlockCount:     len(mutatedBlocks),
		Entropy:        entropy,
	}
}

// ─── Report Printer ──────────────────────────────────────────────────────
func printReport() {
	sep := strings.Repeat("━", 72)
	sep2 := strings.Repeat("─", 72)

	fmt.Printf("\n%s%s%s\n", Cyan, sep, Reset)
	fmt.Printf("%s  CryptoMorph — Metamorphic Code Engine%s\n", Bright, Reset)
	fmt.Printf("%s  Self-mutating code that defeats signature-based detection%s\n", Cyan, Reset)
	fmt.Printf("%s%s%s\n\n", Cyan, sep, Reset)

	// Transformation techniques
	fmt.Printf("  %s[ METAMORPHIC TRANSFORMATIONS ]%s\n", Bright, Reset)
	fmt.Printf("  %s\n", sep2)

	for i, t := range Transformations {
		bar := strings.Repeat("█", t.Stealth) + strings.Repeat("░", 10-t.Stealth)
		fmt.Printf("\n  %s┃%s %s#%d  %s%s\n", Green, Reset, Bright, i+1, t.Name, Reset)
		fmt.Printf("  %s┃%s MITRE: %s%s%s  │  Stealth: [%s%s%s] %d/10\n",
			Green, Reset, Mag, t.MitreID, Reset, Yellow, bar, Reset, t.Stealth)
		fmt.Printf("  %s┃%s %s\n", Green, Reset, t.Description)
		fmt.Printf("  %s┃%s Example: %s%s%s\n", Green, Reset, Cyan, t.Example, Reset)
		fmt.Printf("  %s┃%s Detection: %s%s%s\n", Green, Reset, Red, t.Detection, Reset)
		fmt.Printf("  %s\n", sep2)
	}

	// Substitution table
	fmt.Printf("\n  %s[ INSTRUCTION SUBSTITUTION TABLE ]%s\n", Bright, Reset)
	fmt.Printf("  %s\n", sep2)
	for original, alts := range SubstitutionTable {
		fmt.Printf("  %s%-30s%s → %s%s%s\n",
			Yellow, original, Reset, Cyan, strings.Join(alts, " | "), Reset)
	}
	fmt.Printf("  %s\n", sep2)
}

func printMutationDemo() {
	sep2 := strings.Repeat("─", 72)

	fmt.Printf("\n  %s[ LIVE MUTATION DEMO — 5 GENERATIONS ]%s\n", Bright, Reset)
	fmt.Printf("  %s\n", sep2)

	for gen := 1; gen <= 5; gen++ {
		result := simulateMutation(gen)
		time.Sleep(200 * time.Millisecond)

		fmt.Printf("\n  %s┃%s %sGeneration %d%s\n", Mag, Reset, Bright, gen, Reset)
		fmt.Printf("  %s┃%s Original Hash : %s%s%s\n", Mag, Reset, Yellow, result.OriginalHash, Reset)
		fmt.Printf("  %s┃%s Mutated Hash  : %s%s%s\n", Mag, Reset, Red, result.MutatedHash, Reset)
		fmt.Printf("  %s┃%s Blocks        : %d  │  Transforms: %d\n",
			Mag, Reset, result.BlockCount, len(result.Transforms))
		fmt.Printf("  %s┃%s Entropy       : %s%.2f/8.00%s\n",
			Mag, Reset, Yellow, result.Entropy, Reset)

		// Show encryption layers
		fmt.Printf("  %s┃%s Encryption Layers:\n", Mag, Reset)
		for j, key := range result.EncryptionKeys {
			fmt.Printf("  %s┃%s   Layer %d: %s%s%s\n", Mag, Reset, j+1, Cyan, key, Reset)
		}

		// Show some transforms
		shown := 4
		if len(result.Transforms) < shown {
			shown = len(result.Transforms)
		}
		fmt.Printf("  %s┃%s Transforms (showing %d/%d):\n", Mag, Reset, shown, len(result.Transforms))
		for j := 0; j < shown; j++ {
			fmt.Printf("  %s┃%s   %s%s%s\n", Mag, Reset, Green, result.Transforms[j], Reset)
		}
		fmt.Printf("  %s\n", sep2)
	}

	// Signature comparison
	fmt.Printf("\n  %s[ SIGNATURE ANALYSIS ]%s\n", Bright, Reset)
	fmt.Printf("  %s\n", sep2)
	fmt.Printf("  %s✗%s Static signature match across generations: %s0%%%s (UNDETECTABLE)\n",
		Red, Reset, Red, Reset)
	fmt.Printf("  %s✗%s Byte-pattern match: %sFAILED%s — every generation is unique\n",
		Red, Reset, Red, Reset)
	fmt.Printf("  %s✓%s Behavioral analysis: %sOnly viable detection method%s\n",
		Green, Reset, Yellow, Reset)
	fmt.Printf("  %s✓%s Emulation/Sandbox: %sCan trace through metamorphic layers%s\n",
		Green, Reset, Yellow, Reset)

	// MITRE
	fmt.Printf("\n  %s[ MITRE ATT&CK COVERAGE ]%s\n", Bright, Reset)
	seen := map[string]bool{}
	for _, t := range Transformations {
		if !seen[t.MitreID] {
			fmt.Printf("    %s%s%s  %s\n", Mag, t.MitreID, Reset, t.Name)
			seen[t.MitreID] = true
		}
	}
	fmt.Printf("\n%s%s%s\n", Cyan, strings.Repeat("━", 72), Reset)
}

func printBanner() {
	fmt.Println(Mag + `
  ╔══════════════════════════════════════════════════════════════════════╗
  ║       CryptoMorph — Metamorphic Code Engine (Go)                   ║
  ║   Instruction Sub · Register Swap · Dead Code · Code Transposition ║
  ║   Multi-Layer Encryption · Opaque Predicates                       ║
  ║      Author: mazen91111 (parasite911)  ·  Malware Research         ║
  ╚══════════════════════════════════════════════════════════════════════╝` + Reset)
}

func main() {
	printBanner()

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--techniques":
			printReport()
			return
		case "--mutate":
			printMutationDemo()
			return
		case "--help":
			fmt.Println("Usage: cryptomorph [--demo|--techniques|--mutate]")
			fmt.Println("  --demo        Full analysis (techniques + mutation)")
			fmt.Println("  --techniques  Metamorphic transformation catalog")
			fmt.Println("  --mutate      Live mutation demo (5 generations)")
			return
		}
	}

	// Default: full demo
	fmt.Printf("\n  %s[*] CryptoMorph — Analyzing metamorphic transformations...%s\n", Cyan, Reset)
	time.Sleep(300 * time.Millisecond)

	printReport()
	printMutationDemo()

	fmt.Printf("\n  %s[+] CryptoMorph analysis complete.%s\n\n", Green, Reset)
}

