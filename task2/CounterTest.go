package task2

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"
	"os"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/joho/godotenv"
	mycounter "github.com/wyzfzu/dapp_study/counter"
)

func TestCounter() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal(err)
	}
	infuraURL := os.Getenv("INFURA_URL")
	client, err := ethclient.Dial(infuraURL)
	if err != nil {
		log.Fatal(err)
	}

	privateKey := os.Getenv("PRIVATE_KEY")
	privateKeyECDSA, err := crypto.HexToECDSA(privateKey)
	if err != nil {
		log.Fatal(err)
	}
	publicKey := privateKeyECDSA.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("public key is not ecdsa.PublicKey type")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}

	value := big.NewInt(1000000) // in wei (1 eth)
	gasLimit := uint64(21000)    // in units
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	targetAddress := os.Getenv("TARGET_ADDRESS")
	toAddress := common.HexToAddress(targetAddress)

	var data []byte
	tx := types.NewTransaction(nonce, toAddress, value, gasLimit, gasPrice, data)

	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKeyECDSA, chainID)
	if err != nil {
		log.Fatal(err)
	}
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)     // in wei
	auth.GasLimit = uint64(300000) // in units
	auth.GasPrice = gasPrice

	address, tx, instance, err := mycounter.DeployMycounter(auth, client)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(address.Hex())
	fmt.Println(tx.Hash().Hex())

	fmt.Println("Waiting for the deployment transaction to be mined...")
	receipt, err := bind.WaitMined(context.Background(), client, tx)
	if err != nil {
		log.Fatal(err)
	}

	// 检查交易状态
	if receipt.Status == 0 {
		log.Fatal("Deployment transaction failed")
	}

	fmt.Println("Contract deployed successfully at block:", receipt.BlockNumber)
	nonce, err = client.PendingNonceAt(context.Background(), auth.From)
	if err != nil {
		log.Fatal(err)
	}
	auth.Nonce = big.NewInt(int64(nonce))

	cnt, err := instance.Count(nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("count before increase: ", cnt)

	result, err := instance.IncreaseCount(auth)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("count after increase: ", result)

	_ = instance
}

const (
	contractAddr = "0x2A33b490F9D91F239E7704E65d738C1E9Ae05a2A"
)

func ExecCounter() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal(err)
	}
	infuraURL := os.Getenv("INFURA_URL")
	client, err := ethclient.Dial(infuraURL)
	if err != nil {
		log.Fatal(err)
	}
	counterContract, err := mycounter.NewMycounter(common.HexToAddress(contractAddr), client)
	if err != nil {
		log.Fatal(err)
	}

	privateKey := os.Getenv("PRIVATE_KEY")
	privateKeyECDSA, err := crypto.HexToECDSA(privateKey)
	if err != nil {
		log.Fatal(err)
	}

	opt, err := bind.NewKeyedTransactorWithChainID(privateKeyECDSA, big.NewInt(11155111))
	if err != nil {
		log.Fatal(err)
	}
	callOpt := &bind.CallOpts{Context: context.Background()}
	valueInContract, err := counterContract.Count(callOpt)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("origin value:", valueInContract)

	tx, err := counterContract.IncreaseCount(opt)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("tx hash:", tx.Hash().Hex())

	receipt, err := bind.WaitMined(context.Background(), client, tx)
	if err != nil {
		log.Fatal(err)
	}

	if receipt.Status == 0 {
		fmt.Println("❌ 交易失败！")
		return
	}

	fmt.Printf("✅ 交易确认！区块: %d, Gas 使用: %d\n",
		receipt.BlockNumber, receipt.GasUsed)

	callOpt = &bind.CallOpts{Context: context.Background()}
	valueInContract, err = counterContract.Count(callOpt)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("after increase value:", valueInContract)

	_ = counterContract
}
