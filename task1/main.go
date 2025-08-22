package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	// 链接到eth网络
	//client, err := ethclient.Dial("https://cloudflare-eth.com")
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/INFURA_API_KEY")
	if err != nil {
		log.Fatalf("无法连接到eth网络:%v\n", err)
	}
	defer client.Close()
	fmt.Println("成功链接到以太坊网络")

	// 获取当前区块号
	blockNumber, err := client.BlockByNumber(context.Background(), nil)
	if err != nil {
		log.Fatalf("获取区块号失败:%v\n", err)
	}
	fmt.Printf("当前区块号: %d\n", blockNumber)
	fmt.Printf("区块# %d 信息:\n", blockNumber.Number().Uint64())
	fmt.Printf("区块哈希: %d \n", blockNumber.Hash().Hex())
	fmt.Printf("时间戳: %d \n", time.Unix(int64(blockNumber.Time()), 0))
	fmt.Printf("交易数量:# %d \n", len(blockNumber.Transactions()))
	fmt.Printf("矿工地址：# %d \n", blockNumber.Coinbase().Hex())
	fmt.Printf("难度: %s\n", blockNumber.Difficulty().String())
	fmt.Printf("Gas 限制: %d\n", blockNumber.GasLimit())
	fmt.Printf("Gas 使用: %d\n", blockNumber.GasUsed())

	if len(blockNumber.Transactions()) > 0 {
		tx := blockNumber.Transactions()[0]
		fmt.Printf("\n第一笔交易信息:\n")
		fmt.Printf("交易哈希: %s\n", tx.Hash().Hex())
		//fmt.Printf("发送方: %s\n", tx.From().Hex())
		if tx.To() != nil {
			fmt.Printf("接收方: %s\n", tx.To().Hex())
		}
		fmt.Printf("金额: %s ETH\n", weiToEth(tx.Value()))
		fmt.Printf("Gas 价格: %s Gwei\n", tx.GasPrice())
		fmt.Printf("Gas 限制: %d\n", tx.Gas())
		fmt.Printf("\n第一笔交易结束**************\n")
	}

	// 2.查询账户余额
	fromAddress := common.HexToAddress("fromAddress")
	toAddress := common.HexToAddress("toAddress")
	queryBalance(client, fromAddress, toAddress)

	// 3.设置要交易的eth数额
	value := big.NewInt(10000000000000000) // 0.01 ETH (10^16 Wei)
	fmt.Printf("当前要交易的eth value:%v eth\n", WeiToEthString(value))

	// 获取当前nonce
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatalf("获取nonce失败:%v\n", err)
	}
	fmt.Printf("当前nonce：%v \n", nonce)

	// 获取当前gas价格
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatalf("<UNK>获取当前gas失败<UNK>:%v\n", err)
	}
	fmt.Printf("当前gas价格:%v Gwei \n", weiToGwei(gasPrice))

	// 设置gas限制（普通转账通常为21000）
	gasLimit := uint64(21000)

	gasCost := new(big.Int).Mul(gasPrice, new(big.Int).SetUint64(gasLimit))
	fmt.Printf("Gas费用: %v ETH\n", WeiToEthString(gasCost))

	// 创建交易
	tx := types.NewTransaction(nonce, toAddress, value, gasLimit, gasPrice, nil)

	// 获取chain id
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatalf("<UNK>获取chain id失败:%v\n", err)
	}

	// 签名交易
	privateKey, _ := crypto.HexToECDSA("privateKey")
	signer := types.NewEIP155Signer(chainID)
	signerTx, err := types.SignTx(tx, signer, privateKey)
	if err != nil {
		log.Fatalf("<UNK>签名失败tx<UNK>:%v\n", err)
	}

	// 发送交易
	err = client.SendTransaction(context.Background(), signerTx)
	if err != nil {
		log.Fatalf("<UNK>发送交易失败<UNK>:%v\n", err)
	}

	fmt.Printf("<UNK>交易发送成功，signTxHash:%v \n", signerTx.Hash())

	// 2.查询账户余额
	queryBalance(client, fromAddress, toAddress)
	//publicKey := privateKey.PublicKey
	//publicKeyECDSA := publicKey.(*ecdsa.PublicKey)
}

func queryBalance(client *ethclient.Client, fromAddress common.Address, toAddress common.Address) {

	balance, err := client.BalanceAt(context.Background(), fromAddress, nil)
	if err != nil {
		log.Fatalf("获取余额失败: %v\n", err)
	}
	fmt.Printf("sender地址%v的余额为:%v eth \n", fromAddress.Hex(), weiToEth(balance))

	toBalance, toErr := client.BalanceAt(context.Background(), toAddress, nil)
	if toErr != nil {
		log.Fatalf("获取余额失败: %v\n", err)
	}
	fmt.Printf("recepit地址%v的余额为:%v eth \n", toAddress.Hex(), weiToEth(toBalance))
}

// WeiToEth 将 Wei 转换为 ETH (1 ETH = 10^18 Wei)
func weiToEth(wei *big.Int) *big.Float {
	// 创建转换因子 1e18
	weiFactor := new(big.Float).SetInt(big.NewInt(1e18))

	// 将 Wei 转换为 big.Float
	weiFloat := new(big.Float).SetInt(wei)

	// 计算 ETH 值 (ETH = Wei / 1e18)
	eth := new(big.Float).Quo(weiFloat, weiFactor)

	return eth
}

// WeiToEthString 将 Wei 转换为 ETH 字符串表示
// 精确到 18 位小数，避免浮点数精度问题
func WeiToEthString(wei *big.Int) string {
	eth := weiToEth(wei)
	return eth.Text('f', 18) // 以固定小数位格式输出
}

// 将 Wei 转换为 Gwei
func weiToGwei(wei *big.Int) string {
	gweiValue := new(big.Float)
	gweiValue.SetString(wei.String())
	divisor, _ := new(big.Float).SetString("1000000000")
	result := new(big.Float).Quo(gweiValue, divisor)
	return result.Text('f', 9)
}
