package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"
	"task2/counter"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {

	deployContract()

}

// 部署合约
func deployContract() {
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/INFURA_API_KEY")
	if err != nil {
		log.Fatal(err)
	}

	privateKey, err := crypto.HexToECDSA("privateKey")

	if err != nil {
		log.Fatal(err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)

	if !ok {
		log.Fatal("error casting public key to ECDSA")
	}
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}

	// gasPrice, err := client.SuggestGasPrice(context.Background())
	// if err != nil {
	// 	log.Fatal(err)
	// }

	chaiID, err := client.NetworkID(context.Background())

	if err != nil {
		log.Fatal(err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chaiID)
	if err != nil {
		log.Fatal(err)
	}
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)     // in wei
	auth.GasLimit = uint64(300000) // in units
	auth.GasPrice = big.NewInt(int64(94579546054))

	address, tx, instance, err := counter.DeployCounter(auth, client)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Store contract deployed to:", address.Hex())
	fmt.Println("Transaction hash:", tx.Hash().Hex())

	_ = instance

	callContract(address)

}

func callContract(contractAddress common.Address) {

	client, err := ethclient.Dial("https://sepolia.infura.io/v3/INFURA_API_KEY")
	if err != nil {
		log.Fatal(err)
	}

	privateKey, err := crypto.HexToECDSA("privateKey")
	if err != nil {
		log.Fatal(err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	chainId, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainId)
	if err != nil {
		log.Fatal(err)
	}

	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)
	auth.GasLimit = uint64(300000)
	auth.GasPrice = gasPrice

	instance, err := counter.NewCounter(contractAddress, client)
	if err != nil {
		log.Fatal(err)
	}

	// 调用 increment 方法
	tx, err := instance.Increment(auth)
	if err != nil {
		log.Fatal("Failed to send transaction:", err)
	}
	fmt.Println("Increment transaction sent:", tx.Hash().Hex())

	// 等待交易确认
	receipt, err := bind.WaitMined(context.Background(), client, tx)
	if err != nil {
		log.Fatal("Transaction not mined:", err)
	}
	fmt.Println("Transaction mined in block:", receipt.BlockNumber)

	// 获取当前计数器值
	countValue, err := instance.GetCount(nil)
	if err != nil {
		log.Fatal("Failed to get count:", err)
	}

	fmt.Printf("Current count: %v\n", countValue)
}
