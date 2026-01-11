package task1

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"os"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/joho/godotenv"
)

func QueryBlock() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal(err)
	}
	infuraURL := os.Getenv("INFURA_URL")
	client, err := ethclient.Dial(infuraURL)
	if err != nil {
		log.Fatal(err)
	}

	blockNumber := big.NewInt(5671744)

	block, err := client.BlockByNumber(context.Background(), blockNumber)
	fmt.Println("区块信息: ")
	fmt.Println("区块编号：", block.Number().Uint64())
	fmt.Println("区块时间：", block.Time())
	fmt.Println("区块的哈希：", block.Hash().Hex())
	fmt.Println("区块的交易数：", len(block.Transactions()))
	txCount, err := client.TransactionCount(context.Background(), block.Hash())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("区块的交易数：", txCount)

}
