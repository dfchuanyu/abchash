package main

import (
	"cloud-platform/backend/internal/modules/channel"
	"encoding/json"
	"fmt"
	"log"

	"cloud-platform/backend/internal/modules/admin"
	"cloud-platform/backend/internal/modules/kyc"
	"cloud-platform/backend/internal/modules/miner"
	"cloud-platform/backend/internal/modules/payment"
	"cloud-platform/backend/internal/modules/profitability"
	"cloud-platform/backend/internal/shared/config"
	"cloud-platform/backend/internal/shared/db"

	"golang.org/x/crypto/bcrypt"
)

func toJSON(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// FAQItem FAQ 问答条目
type FAQItem struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	if err := db.Init(cfg.Database); err != nil {
		log.Fatalf("Failed to init database: %v", err)
	}
	defer db.Close()

	if err := db.SyncTables(
		new(admin.Admin),
		new(kyc.KYCRequest),
		new(miner.Miner),
		new(miner.HostedMiner),
		new(miner.DirectMiner),
		new(payment.PaymentMethod),
		new(profitability.DailyEarningRecord),
		new(channel.Channel),
		new(channel.ChannelUserLink),
		new(channel.ChannelCommission),
	); err != nil {
		log.Fatalf("Failed to sync tables: %v", err)
	}
	fmt.Println("Database tables synced.")

	// ===== 0. 创建默认管理员 =====
	seedAdmin()

	// ===== 1. 创建矿机基础数据 =====
	miners := []*miner.Miner{
		{
			Slug:             "volcminer-d3",
			Name:             "VolcMiner D3",
			HashrateValue:    18,
			HashrateUnit:     "G",
			PowerValue:       3725,
			PowerUnit:        "W",
			EfficiencyValue:  229,
			EfficiencyUnit:   "J/GH",
			Algorithm:        "Scrypt",
			Currency:         "BTC,BCH,BSV",
			CoolingMethod:    "Air-Cooling",
			FunctionDesc:     "LTC Scrypt Air cooling Miner",
			Images:           toJSON([]string{"/images/miners/miner-d3.png", "/images/miners/miner-d1.png", "/images/miners/miner-d1-mini.png"}),
			Model:            "D3",
			AlgorithmDetail:  "Scrypt | LTC + DOGE",
			HashrateDetail:   "18 ±3% GH/s",
			PowerDetail:      "3725 ±10% Watt",
			EfficiencyDetail: "229 ±10% J/GH",
			PowerSupply:      "Single-Phase AC Power supply",
			Voltage:          "220 Volt",
			Frequency:        "47 ~ 63 Hz",
			Amperage:         "20 Amp",
			Ethernet:         "RJ45 Ethernet 10/100M",
			Dimensions:       "400*195*290 mm",
			PackageDimensions: "520*310*410 mm",
			NetWeight:        "14.5 Kg",
			GrossWeight:      "18.2 Kg",
			NoiseLevel:       "75",
			Notes: toJSON([]string{
				"1. Do not connect input voltage may lead to miner damage.",
				"2. Two AC input wires, each carrying 14 Amps.",
				"3. It is recommended to operate below 2008 meters altitude.",
			}),
			PurchaseGuide: toJSON([]string{
				"1. The above retail prices does not include shipping cost, customs duties and taxes (if applicable).",
				"2. Once an order is submitted, we will not entertain requests to cancel the order, refund any portion of the tendered amount, or change the ordered item(s) to different item(s) or batches.",
				"3. The images shown are for reference only; the final shipped version shall prevail.",
			}),
			ShippingDetails: toJSON([]string{
				"1. The production location is determined according to customer demand and the product(s) will be delivered from Hong Kong.",
				"2. Shipments for orders on which we have received full payment will be arranged on a first-paid first-shipped basis.",
				"3. You will be responsible for any customs delays or returns due to a lack of proper documentation.",
			}),
			Warranty: toJSON([]string{
				"1. A 180-day warranty period starts from the shipping date.",
				"2. The warranty only applies to the original purchaser who directly purchased the machine from us.",
				"3. We will not be liable for any damages arising from the user's failure to use the product according to the given instructions.",
			}),
			SortOrder: 100,
		},
		{
			Slug:             "volcminer-d1",
			Name:             "VolcMiner D1",
			HashrateValue:    16,
			HashrateUnit:     "G",
			PowerValue:       3725,
			PowerUnit:        "W",
			EfficiencyValue:  233,
			EfficiencyUnit:   "J/GH",
			Algorithm:        "Scrypt",
			Currency:         "BTC,BCH,BSV",
			CoolingMethod:    "Air-Cooling",
			FunctionDesc:     "LTC Scrypt Air cooling Miner",
			Images:           toJSON([]string{"/images/miners/miner-d1.png", "/images/miners/miner-d3.png", "/images/miners/miner-d1-mini.png"}),
			Model:            "D1",
			AlgorithmDetail:  "Scrypt | LTC + DOGE",
			HashrateDetail:   "16 ±3% GH/s",
			PowerDetail:      "3725 ±10% Watt",
			EfficiencyDetail: "233 ±10% J/GH",
			PowerSupply:      "Single-Phase AC Power supply",
			Voltage:          "220 Volt",
			Frequency:        "47 ~ 63 Hz",
			Amperage:         "20 Amp",
			Ethernet:         "RJ45 Ethernet 10/100M",
			Dimensions:       "400*195*290 mm",
			PackageDimensions: "520*310*410 mm",
			NetWeight:        "13.5 Kg",
			GrossWeight:      "17.0 Kg",
			NoiseLevel:       "75",
			Notes: toJSON([]string{
				"1. Do not connect input voltage may lead to miner damage.",
				"2. Two AC input wires, each carrying 14 Amps.",
				"3. It is recommended to operate below 2008 meters altitude.",
			}),
			PurchaseGuide: toJSON([]string{
				"1. The above retail prices does not include shipping cost, customs duties and taxes (if applicable).",
				"2. Once an order is submitted, we will not entertain requests to cancel the order.",
				"3. The images shown are for reference only; the final shipped version shall prevail.",
			}),
			ShippingDetails: toJSON([]string{
				"1. The production location is determined according to customer demand and the product(s) will be delivered from Hong Kong.",
				"2. Shipments for orders on which we have received full payment will be arranged on a first-paid first-shipped basis.",
				"3. You will be responsible for any customs delays or returns due to a lack of proper documentation.",
			}),
			Warranty: toJSON([]string{
				"1. A 180-day warranty period starts from the shipping date.",
				"2. The warranty only applies to the original purchaser who directly purchased the machine from us.",
				"3. We will not be liable for any damages arising from the user's failure to use the product according to the given instructions.",
			}),
			SortOrder: 90,
		},
		{
			Slug:             "volcminer-d1-hydro",
			Name:             "VolcMiner D1 Hydro",
			HashrateValue:    33,
			HashrateUnit:     "G",
			PowerValue:       3725,
			PowerUnit:        "W",
			EfficiencyValue:  113,
			EfficiencyUnit:   "J/GH",
			Algorithm:        "Scrypt",
			Currency:         "BTC,BCH,BSV",
			CoolingMethod:    "Water-Cooling",
			FunctionDesc:     "LTC Scrypt Water cooling Miner",
			Images:           toJSON([]string{"/images/miners/miner-d1-hydro.png", "/images/miners/miner-d1.png", "/images/miners/miner-d3.png"}),
			Model:            "D1 Hydro",
			AlgorithmDetail:  "Scrypt | LTC + DOGE",
			HashrateDetail:   "33 ±3% GH/s",
			PowerDetail:      "3725 ±10% Watt",
			EfficiencyDetail: "113 ±10% J/GH",
			PowerSupply:      "Single-Phase AC Power supply",
			Voltage:          "220 Volt",
			Frequency:        "47 ~ 63 Hz",
			Amperage:         "25 Amp",
			Ethernet:         "RJ45 Ethernet 10/100M",
			Dimensions:       "450*220*320 mm",
			PackageDimensions: "580*340*450 mm",
			NetWeight:        "22.5 Kg",
			GrossWeight:      "28.0 Kg",
			NoiseLevel:       "45",
			Notes: toJSON([]string{
				"1. Water cooling system requires proper water circulation setup.",
				"2. Do not connect input voltage may lead to miner damage.",
				"3. It is recommended to operate below 2008 meters altitude.",
			}),
			PurchaseGuide: toJSON([]string{
				"1. The above retail prices does not include shipping cost, customs duties and taxes (if applicable).",
				"2. Once an order is submitted, we will not entertain requests to cancel the order.",
				"3. The images shown are for reference only; the final shipped version shall prevail.",
			}),
			ShippingDetails: toJSON([]string{
				"1. The production location is determined according to customer demand and the product(s) will be delivered from Hong Kong.",
				"2. Shipments for orders on which we have received full payment will be arranged on a first-paid first-shipped basis.",
				"3. You will be responsible for any customs delays or returns due to a lack of proper documentation.",
			}),
			Warranty: toJSON([]string{
				"1. A 180-day warranty period starts from the shipping date.",
				"2. The warranty only applies to the original purchaser who directly purchased the machine from us.",
				"3. We will not be liable for any damages arising from the user's failure to use the product according to the given instructions.",
			}),
			SortOrder: 80,
		},
		{
			Slug:             "volcminer-d1-mini-pre",
			Name:             "VolcMiner D1 Mini Pre",
			HashrateValue:    2.2,
			HashrateUnit:     "G",
			PowerValue:       500,
			PowerUnit:        "W",
			EfficiencyValue:  227,
			EfficiencyUnit:   "J/GH",
			Algorithm:        "Scrypt",
			Currency:         "BTC,BCH,BSV",
			CoolingMethod:    "Air-Cooling",
			FunctionDesc:     "LTC Scrypt Air cooling Miner",
			Images:           toJSON([]string{"/images/miners/miner-d1-mini.png", "/images/miners/miner-d1.png", "/images/miners/miner-d3.png"}),
			Model:            "D1 Mini Pre",
			AlgorithmDetail:  "Scrypt | LTC + DOGE",
			HashrateDetail:   "2.2 ±3% GH/s",
			PowerDetail:      "500 ±10% Watt",
			EfficiencyDetail: "227 ±10% J/GH",
			PowerSupply:      "Single-Phase AC Power supply",
			Voltage:          "220 Volt",
			Frequency:        "47 ~ 63 Hz",
			Amperage:         "5 Amp",
			Ethernet:         "RJ45 Ethernet 10/100M",
			Dimensions:       "195*195*290 mm",
			PackageDimensions: "280*280*380 mm",
			NetWeight:        "4.7 Kg",
			GrossWeight:      "6.15 Kg",
			NoiseLevel:       "50",
			Notes: toJSON([]string{
				"1. Perfect for home mining setup.",
				"2. Low noise design suitable for residential use.",
				"3. Plug and play installation.",
			}),
			PurchaseGuide: toJSON([]string{
				"1. The above retail prices does not include shipping cost, customs duties and taxes (if applicable).",
				"2. Once an order is submitted, we will not entertain requests to cancel the order.",
				"3. The images shown are for reference only; the final shipped version shall prevail.",
			}),
			ShippingDetails: toJSON([]string{
				"1. The production location is determined according to customer demand and the product(s) will be delivered from Hong Kong.",
				"2. Shipments for orders on which we have received full payment will be arranged on a first-paid first-shipped basis.",
				"3. You will be responsible for any customs delays or returns due to a lack of proper documentation.",
			}),
			Warranty: toJSON([]string{
				"1. A 180-day warranty period starts from the shipping date.",
				"2. The warranty only applies to the original purchaser who directly purchased the machine from us.",
				"3. We will not be liable for any damages arising from the user's failure to use the product according to the given instructions.",
			}),
			SortOrder: 70,
		},
		{
			Slug:             "volcminer-d1-mini-pre-wifi",
			Name:             "VolcMiner D1 Mini Pre - WiFi",
			HashrateValue:    2.2,
			HashrateUnit:     "G",
			PowerValue:       500,
			PowerUnit:        "W",
			EfficiencyValue:  227,
			EfficiencyUnit:   "J/GH",
			Algorithm:        "Scrypt",
			Currency:         "BTC,BCH,BSV",
			CoolingMethod:    "Air-Cooling",
			FunctionDesc:     "LTC Scrypt Air cooling Miner with WiFi",
			Images:           toJSON([]string{"/images/miners/miner-d1-mini-wifi.png", "/images/miners/miner-d1-mini.png", "/images/miners/miner-d1.png"}),
			Model:            "D1 Mini Pre WiFi",
			AlgorithmDetail:  "Scrypt | LTC + DOGE",
			HashrateDetail:   "2.2 ±3% GH/s",
			PowerDetail:      "500 ±10% Watt",
			EfficiencyDetail: "227 ±10% J/GH",
			PowerSupply:      "Single-Phase AC Power supply",
			Voltage:          "220 Volt",
			Frequency:        "47 ~ 63 Hz",
			Amperage:         "5 Amp",
			Ethernet:         "WiFi 802.11 b/g/n + RJ45 Ethernet 10/100M",
			Dimensions:       "195*195*290 mm",
			PackageDimensions: "280*280*380 mm",
			NetWeight:        "4.8 Kg",
			GrossWeight:      "6.25 Kg",
			NoiseLevel:       "50",
			Notes: toJSON([]string{
				"1. Perfect for home mining setup with WiFi connectivity.",
				"2. Low noise design suitable for residential use.",
				"3. Plug and play installation.",
			}),
			PurchaseGuide: toJSON([]string{
				"1. The above retail prices does not include shipping cost, customs duties and taxes (if applicable).",
				"2. Once an order is submitted, we will not entertain requests to cancel the order.",
				"3. The images shown are for reference only; the final shipped version shall prevail.",
			}),
			ShippingDetails: toJSON([]string{
				"1. Ships directly to your address worldwide.",
				"2. Shipments for orders on which we have received full payment will be arranged on a first-paid first-shipped basis.",
				"3. You will be responsible for any customs delays or returns due to a lack of proper documentation.",
			}),
			Warranty: toJSON([]string{
				"1. A 180-day warranty period starts from the shipping date.",
				"2. The warranty only applies to the original purchaser who directly purchased the machine from us.",
				"3. We will not be liable for any damages arising from the user's failure to use the product according to the given instructions.",
			}),
			SortOrder: 60,
		},
		{
			Slug:             "volcminer-d1-pro",
			Name:             "VolcMiner D1 Pro",
			HashrateValue:    16,
			HashrateUnit:     "G",
			PowerValue:       7500,
			PowerUnit:        "W",
			EfficiencyValue:  185,
			EfficiencyUnit:   "J/GH",
			Algorithm:        "Scrypt",
			Currency:         "BTC,BCH,BSV",
			CoolingMethod:    "Air-Cooling",
			FunctionDesc:     "LTC Scrypt Air cooling Miner",
			Images:           toJSON([]string{"/images/miners/hosted-miner-main.png", "/images/miners/miner-d1.png", "/images/miners/miner-d3.png"}),
			Model:            "D1 Pro",
			AlgorithmDetail:  "Scrypt | LTC + DOGE",
			HashrateDetail:   "16 GH/s",
			PowerDetail:      "7500 ±5% Watt",
			EfficiencyDetail: "185 J/G",
			PowerSupply:      "Single-Phase AC Power supply",
			Voltage:          "220 Volt",
			Frequency:        "47 ~ 63 Hz",
			Amperage:         "40 Amp",
			Ethernet:         "RJ45 Ethernet 10/100M",
			Dimensions:       "500*250*350 mm",
			PackageDimensions: "620*370*470 mm",
			NetWeight:        "25 Kg",
			GrossWeight:      "30 Kg",
			NoiseLevel:       "80",
			Notes:          toJSON([]string{}),
			PurchaseGuide:  toJSON([]string{}),
			ShippingDetails: toJSON([]string{}),
			Warranty:       toJSON([]string{}),
			SortOrder: 85,
		},
	}

	// 先清空旧数据
	db.Engine().Exec("DELETE FROM direct_miners")
	db.Engine().Exec("DELETE FROM hosted_miners")
	db.Engine().Exec("DELETE FROM miners")
	fmt.Println("Cleared old data.")

	// 插入基础矿机数据
	minerIDMap := make(map[string]int64) // slug -> id
	for _, m := range miners {
		m.NormalizeDisplayStrings()
		_, err := db.Engine().Insert(m)
		if err != nil {
			log.Printf("Failed to insert miner %s: %v", m.Slug, err)
			continue
		}
		minerIDMap[m.Slug] = m.ID
		fmt.Printf("Inserted miner: %s (ID=%d)\n", m.Slug, m.ID)
	}

	// ===== 2. 创建在架矿机数据 =====
	hostedMiners := []*miner.HostedMiner{
		{
			MinerID:       minerIDMap["volcminer-d3"],
			Slug:          "hosted-volcminer-d3",
			Badge:         "HOT",
			Status:        "active",
			Price:         6537.23,
			PriceUnit:     "$",
			UnitPrice:     "$13.50/T",
			Deposit:       "$280.00/unit",
			OtherFee:      "$1.10/T",
			HostingFee:    "$0.0780/kWh",
			HostingDaily:  "$7.00/unit/day",
			HostingFeeUnit: "$300",
			BatchTotal:    150,
			AvailableQty:  120,
			SoldPercentage: "20%",
			TotalSold:     "Historical Sales Record",
			Pool:          "BPC",
			EffectiveDate: "Est. 2025/12/15",
			ListDate:      "2024/8/1",
			EstimatedDelivery: "2025/01/15",
			Location:      "Hosted Farm",
			SaleStatus:    "Pre-sale",
			PaymentMethod: "None",
			TaxRate:        0.06,
			TaxDesc:        "Consumption Tax",
			DepositHint:    "Monthly deposit required",
			WarrantyPeriod: "2025/12/15",
			HasAfterSale:   "No",
			PaybackPeriod:  "312 days",
			OpexRatio:      "28%",
			FeeDescription: toJSON([]string{
				"Machine price: $6,537.23/unit, includes hardware purchase cost.",
				"Hosting deposit: $280.00/unit, prepaid to secure the slot, refunded at end of service.",
				"Other fees: $380.00/unit, including shipping, customs clearance, tariffs, and installation.",
				"Hosting fee: $0.0780/kWh, includes electricity and maintenance.",
				"Repair fee: Manufacturer provides 360-day warranty from shipment date.",
				"Exit fee: Based on actual costs, borne by the user.",
			}),
			FAQ: toJSON([]FAQItem{
				{
					Question: "How soon can I start mining after purchase?",
					Answer:   "VolcMiner D3 is a pre-sale batch, estimated to start running Dec 15, 2025. After purchase, we arrange transportation and deployment — the entire process takes about 15-20 business days. Mining starts automatically after deployment, with earnings credited to your account from T+1.",
				},
				{
					Question: "How do I configure mining pool settings?",
					Answer:   "After purchase, find your miner contract on the 'My Contracts' page. Click into it to configure pool addresses. We support major pools including BPC. If not configured, the system defaults to ABCHash's partner pool.",
				},
				{
					Question: "How does VolcMiner D3 compare to other miners on the market?",
					Answer:   "VolcMiner D3 uses the latest generation chip, delivering 18 GH/s at 229 J/GH efficiency — industry-leading performance. Compared to similar products, its superior efficiency means lower electricity costs at the same hashrate and higher ROI.",
				},
				{
					Question: "Is the hosting deposit refundable?",
					Answer:   "The hosting deposit is fully refunded to your account after the service period ends, provided there are no outstanding fees or equipment damage. The deposit primarily secures the slot and covers potential electricity cost fluctuations.",
				},
				{
					Question: "How is electricity billed? Will prices increase?",
					Answer:   "Hosting fee is settled at $0.0780/kWh, including electricity and basic maintenance. The final rate is based on actual farm settlement. We notify customers in advance of any price adjustments. Historically, electricity price fluctuations are minor, typically within ±5%.",
				},
			}),
			Disclaimer: toJSON([]string{
				"1. Per our agreement, once a purchase is completed, exchanges or refunds are not supported.",
				"2. Miner delivery is based on VolcMiner's actual shipment date. ABCHash reserves the right of final interpretation for this sale.",
				"3. The platform is not liable for losses caused by force majeure events.",
			}),
			SortOrder: 100,
		},
		{
			MinerID:       minerIDMap["volcminer-d1-pro"],
			Slug:          "hosted-volcminer-d1-pro",
			Badge:         "FUTURES",
			Status:        "futures",
			Price:         5477.40,
			PriceUnit:     "$",
			UnitPrice:     "$15.30/T",
			Deposit:       "$301.58/unit",
			OtherFee:      "$1.20/T",
			HostingFee:    "$0.0780/kWh",
			HostingDaily:  "$10.06/unit/day",
			HostingFeeUnit: "$355",
			BatchTotal:    200,
			AvailableQty:  190,
			SoldPercentage: "30%",
			TotalSold:     "Historical Sales Record",
			Pool:          "BPC",
			EffectiveDate: "Est. 2025/11/28",
			ListDate:      "2024/6/1",
			EstimatedDelivery: "2024/12/30",
			Location:      "Hosted Farm",
			SaleStatus:    "Pre-sale",
			PaymentMethod: "None",
			TaxRate:        0.06,
			TaxDesc:        "Consumption Tax",
			DepositHint:    "Monthly deposit required",
			WarrantyPeriod: "2025/11/28",
			HasAfterSale:   "No",
			PaybackPeriod:  "355 days",
			OpexRatio:      "30%",
			FeeDescription: toJSON([]string{
				"Machine price: $5,477.4/unit, includes hardware purchase cost.",
				"Hosting deposit: $301.58/unit, prepaid to secure the slot, refunded at end of service.",
				"Other fees: $429.6/unit, including shipping, customs clearance, tariffs, and installation. ABCHash handles the entire logistics chain.",
				"Hosting fee: $0.0780/kWh, includes electricity and maintenance. Final settlement based on actual farm rates. Any excess will be billed monthly.",
				"Repair fee: Manufacturer provides 360-day warranty from shipment date. After 360 days, repairs are billed at actual cost, deducted from mining earnings.",
				"Exit fee: Includes decommissioning and transportation costs, based on actual expenses, borne by the user.",
			}),
			FAQ: toJSON([]FAQItem{
				{
					Question: "Is VolcMiner D1 Pro futures or in stock?",
					Answer:   "VolcMiner D1 Pro is currently in futures/pre-sale status, with estimated delivery starting Nov 28, 2025. Order now to lock in the current price and slot. Mining starts after delivery. Futures pricing is typically more favorable than spot.",
				},
				{
					Question: "How do I track my miner status after purchase?",
					Answer:   "After purchase, track your miner status in real-time on 'My Contracts' — including shipping progress, deployment status, hashrate, and daily earnings. We also send key milestone notifications via in-app messages and email.",
				},
				{
					Question: "Which is better for me, D1 Pro or D3?",
					Answer:   "D1 Pro has a lower unit price, ideal for budget-conscious investors at $15.30/T. D3 offers higher hashrate (18G vs D1 Pro) with better efficiency, suited for users seeking maximum performance. Choose based on your budget and investment strategy.",
				},
				{
					Question: "What does the $429.6/unit other fee include?",
					Answer:   "Other fees include: international shipping, customs clearance, import duties, and farm installation. ABCHash handles everything from factory dispatch to farm deployment — you don't need to worry about logistics.",
				},
				{
					Question: "How are repair costs calculated after warranty?",
					Answer:   "Manufacturer provides 360-day warranty from shipment date — free repairs for non-human damage during this period. After 360 days, repair costs are billed at actual rates and deducted monthly from your mining earnings to keep your miner running efficiently.",
				},
				{
					Question: "Can I exit mid-contract?",
					Answer:   "Early exit is possible, but you'll need to cover actual decommissioning and transportation costs. We recommend holding for at least one payback cycle (~355 days) for positive returns. Contact support for specific exit procedures and costs.",
				},
			}),
			Disclaimer: toJSON([]string{
				"1. Per our agreement, once a purchase is completed, exchanges or refunds are not supported.",
				"2. Miner delivery is based on VolcMiner's actual shipment date. ABCHash reserves the right of final interpretation for this sale.",
				"3. The platform is not liable for losses caused by force majeure events. Force majeure refers to objective events that cannot be foreseen, avoided, or overcome.",
			}),
			SortOrder: 90,
		},
		{
			MinerID:       minerIDMap["volcminer-d1-hydro"],
			Slug:          "hosted-volcminer-d1-hydro",
			Badge:         "SOLD OUT",
			Status:        "sold_out",
			Price:         10880.00,
			PriceUnit:     "$",
			UnitPrice:     "$12.00/T",
			Deposit:       "$350.00/unit",
			OtherFee:      "$1.50/T",
			HostingFee:    "$0.0780/kWh",
			HostingDaily:  "$10.06/unit/day",
			HostingFeeUnit: "$300",
			BatchTotal:    100,
			AvailableQty:  0,
			SoldPercentage: "100%",
			TotalSold:     "100 units",
			Pool:          "BPC",
			EffectiveDate: "2025/06/01",
			ListDate:      "2024/5/1",
			EstimatedDelivery: "Delivered",
			Location:      "Hosted Farm",
			SaleStatus:    "Sold Out",
			PaymentMethod: "None",
			TaxRate:        0.06,
			TaxDesc:        "Consumption Tax",
			DepositHint:    "Monthly deposit required",
			WarrantyPeriod: "2025/06/01",
			HasAfterSale:   "Yes",
			PaybackPeriod:  "280 days",
			OpexRatio:      "25%",
			FeeDescription: toJSON([]string{
				"Machine price: $10,880.00/unit, includes hardware purchase cost.",
				"Hosting deposit: $350.00/unit.",
				"Hosting fee: $0.0780/kWh.",
			}),
			FAQ: toJSON([]FAQItem{
				{
					Question: "What are the advantages of the D1 Hydro water-cooled version?",
					Answer:   "VolcMiner D1 Hydro uses water cooling technology — quieter, more efficient heat dissipation, more stable operation, and longer lifespan compared to air cooling. The water cooling system maintains chips at optimal temperature ranges, delivering more consistent hashrate output.",
				},
				{
					Question: "Why is this miner sold out?",
					Answer:   "Due to its outstanding performance and efficiency, the D1 Hydro batch of 100 units sold out quickly after launch. We are coordinating with the manufacturer for a new batch. Follow our announcements or contact support to pre-register for the next batch.",
				},
				{
					Question: "Will there be a restock?",
					Answer:   "We are actively communicating with VolcMiner for a new D1 Hydro batch, expected Q3 2025. Follow our announcements or contact support to register your interest — we'll notify you first when the new batch arrives.",
				},
			}),
			Disclaimer: toJSON([]string{
				"1. Per our agreement, once a purchase is completed, exchanges or refunds are not supported.",
				"2. Miner delivery is based on VolcMiner's actual shipment date. ABCHash reserves the right of final interpretation for this sale.",
				"3. The platform is not liable for losses caused by force majeure events.",
			}),
			SortOrder: 80,
		},
		{
			MinerID:       minerIDMap["volcminer-d1-mini-pre"],
			Slug:          "hosted-volcminer-d1-mini-pre",
			Badge:         "",
			Status:        "active",
			Price:         968.00,
			PriceUnit:     "$",
			UnitPrice:     "$5.00/T",
			Deposit:       "$50.00/unit",
			OtherFee:      "$0.50/T",
			HostingFee:    "$0.0780/kWh",
			HostingDaily:  "$1.00/unit/day",
			HostingFeeUnit: "$50",
			BatchTotal:    500,
			AvailableQty:  380,
			SoldPercentage: "24%",
			TotalSold:     "120 units",
			Pool:          "BPC",
			EffectiveDate: "In Stock",
			ListDate:      "2024/9/1",
			EstimatedDelivery: "Immediate",
			Location:      "Hosted Farm",
			SaleStatus:    "Active",
			PaymentMethod: "None",
			TaxRate:        0.06,
			TaxDesc:        "Consumption Tax",
			DepositHint:    "Monthly deposit required",
			WarrantyPeriod: "2026/09/01",
			HasAfterSale:   "No",
			PaybackPeriod:  "420 days",
			OpexRatio:      "35%",
			FeeDescription: toJSON([]string{
				"Machine price: $968.00/unit.",
				"Hosting deposit: $50.00/unit.",
				"Hosting fee: $0.0780/kWh.",
			}),
			FAQ: toJSON([]FAQItem{
				{
					Question: "Who is D1 Mini Pre suitable for?",
					Answer:   "D1 Mini Pre is an entry-level miner at just $968/unit, ideal for first-time miners. The low barrier to entry lets you experience the full mining workflow with minimal capital, understand the earnings model, then scale up when ready.",
				},
				{
					Question: "What are the earnings like for this miner?",
					Answer:   "D1 Mini Pre has modest hashrate so daily earnings per unit are limited, but the low price means lower risk. Based on current prices and network hashrate, the static payback period is approximately 420 days. Consider purchasing multiple units for better overall returns.",
				},
				{
					Question: "Can in-stock units start mining immediately?",
					Answer:   "Yes, D1 Mini Pre is in stock. After purchase, we complete miner deployment within 3-5 business days. Mining starts immediately after. Compared to futures, the advantage of in-stock products is no waiting — you earn sooner.",
				},
				{
					Question: "Can I buy just one unit?",
					Answer:   "Absolutely. D1 Mini Pre has no minimum purchase quantity — you can start with just one unit. That said, we recommend configuring based on your budget, as multiple units deliver more stable earnings.",
				},
				{
					Question: "Is the $50 deposit refundable?",
					Answer:   "The hosting deposit of $50/unit is fully refunded after the service period ends, provided no outstanding fees remain. The low deposit amount primarily secures basic slot and service.",
				},
			}),
			Disclaimer: toJSON([]string{
				"1. Per our agreement, once a purchase is completed, exchanges or refunds are not supported.",
				"2. Miner delivery is based on VolcMiner's actual shipment date. ABCHash reserves the right of final interpretation for this sale.",
				"3. The platform is not liable for losses caused by force majeure events.",
			}),
			SortOrder: 70,
		},
	}

	for _, h := range hostedMiners {
		_, err := db.Engine().Insert(h)
		if err != nil {
			log.Printf("Failed to insert hosted miner %s: %v", h.Slug, err)
			continue
		}
		fmt.Printf("Inserted hosted miner: %s (ID=%d, MinerID=%d)\n", h.Slug, h.ID, h.MinerID)
	}

	// ===== 3. 创建直购矿机数据 =====
	directMiners := []*miner.DirectMiner{
		{
			MinerID:        minerIDMap["volcminer-d1-mini-pre"],
			Slug:           "direct-volcminer-d1-mini-pre",
			Badge:          "DIRECT",
			Status:         "active",
			Price:          936.00,
			OriginalPrice:  1100.00,
			PriceUnit:      "$",
			PricePerG:      "$425.45/G",
			BatchTotal:     300,
			AvailableQty:   250,
			Specification:  "2.2 GH ±5%",
			ShippingDate:   "Spot",
			PaymentMethods: toJSON([]string{"USDT", "BTC", "ETH", "LTC", "DOGE", "USDC"}),
			SortOrder:      100,
		},
		{
			MinerID:        minerIDMap["volcminer-d1-mini-pre-wifi"],
			Slug:           "direct-volcminer-d1-mini-pre-wifi",
			Badge:          "NEW",
			Status:         "active",
			Price:          936.00,
			OriginalPrice:  1100.00,
			PriceUnit:      "$",
			PricePerG:      "$425.45/G",
			BatchTotal:     200,
			AvailableQty:   180,
			Specification:  "2.2 GH ±5%",
			ShippingDate:   "Spot",
			PaymentMethods: toJSON([]string{"USDT", "BTC", "ETH", "LTC", "DOGE", "USDC"}),
			SortOrder:      90,
		},
		{
			MinerID:        minerIDMap["volcminer-d3"],
			Slug:           "direct-volcminer-d3",
			Badge:          "HOT",
			Status:         "active",
			Price:          6537.23,
			OriginalPrice:  7200.00,
			PriceUnit:      "$",
			PricePerG:      "$363.18/G",
			BatchTotal:     80,
			AvailableQty:   55,
			Specification:  "18 GH ±5%",
			ShippingDate:   "In Stock, Fast Ship",
			PaymentMethods: toJSON([]string{"USDT", "BTC", "ETH", "USDT(TRC20)/TRC20"}),
			SortOrder:      80,
		},
		{
			MinerID:        minerIDMap["volcminer-d1"],
			Slug:           "direct-volcminer-d1",
			Badge:          "HOT",
			Status:         "active",
			Price:          6537.23,
			OriginalPrice:  7200.00,
			PriceUnit:      "$",
			PricePerG:      "$408.58/G",
			BatchTotal:     100,
			AvailableQty:   70,
			Specification:  "16 GH ±5%",
			ShippingDate:   "In Stock, Fast Ship",
			PaymentMethods: toJSON([]string{"USDT", "BTC", "ETH", "USDT(TRC20)/TRC20"}),
			SortOrder:      70,
		},
		{
			MinerID:        minerIDMap["volcminer-d1-hydro"],
			Slug:           "direct-volcminer-d1-hydro",
			Badge:          "SOLD OUT",
			Status:         "sold_out",
			Price:          10880.00,
			OriginalPrice:  12000.00,
			PriceUnit:      "$",
			PricePerG:      "$329.70/G",
			BatchTotal:     50,
			AvailableQty:   0,
			Specification:  "33 GH ±5%",
			ShippingDate:   "Pre-sale",
			PaymentMethods: toJSON([]string{"USDT", "BTC", "ETH", "USDT(TRC20)/TRC20"}),
			SortOrder:      60,
		},
	}

	for _, d := range directMiners {
		_, err := db.Engine().Insert(d)
		if err != nil {
			log.Printf("Failed to insert direct miner %s: %v", d.Slug, err)
			continue
		}
		fmt.Printf("Inserted direct miner: %s (ID=%d, MinerID=%d)\n", d.Slug, d.ID, d.MinerID)
	}

	// ===== 4. 初始化支付方式配置 =====
	db.Engine().Exec("DELETE FROM payment_methods")
	fmt.Println("Cleared old payment data.")

	paymentMethods := []*payment.PaymentMethod{
		{
			Currency:     "USDT",
			Name:         "USDT",
			Icon:         "T",
			IconClass:    "iconUSDT",
			ExchangeRate: 1.00,
			RateDesc:     "1 USDT ≈ $1.00",
			Networks:     toJSON([]string{"Arbitrum One", "Optimism", "Ethereum（ERC20）", "Tron (TRC20)", "Polygon (Pos)", "Avalanche C-Chain", "BNB Smart Chain"}),
			Enabled:      true,
			SortOrder:    10,
		},
		{
			Currency:     "USDC",
			Name:         "USDC",
			Icon:         "S",
			IconClass:    "iconUSDC",
			ExchangeRate: 1.00,
			RateDesc:     "1 USDC ≈ $1.00",
			Networks:     toJSON([]string{"Arbitrum One", "Optimism", "Ethereum（ERC20）", "Tron (TRC20)", "Polygon (Pos)", "Avalanche C-Chain", "BNB Smart Chain"}),
			Enabled:      true,
			SortOrder:    20,
		},
		{
			Currency:     "BTC",
			Name:         "BTC",
			Icon:         "B",
			IconClass:    "iconBTC",
			ExchangeRate: 97500.00,
			RateDesc:     "1 BTC ≈ $97,500.00",
			Networks:     toJSON([]string{"Bitcoin"}),
			Enabled:      true,
			SortOrder:    30,
		},
		{
			Currency:     "ETH",
			Name:         "ETH",
			Icon:         "E",
			IconClass:    "iconETH",
			ExchangeRate: 2680.00,
			RateDesc:     "1 ETH ≈ $2,680.00",
			Networks:     toJSON([]string{"Ethereum"}),
			Enabled:      true,
			SortOrder:    40,
		},
	}

	for _, pm := range paymentMethods {
		_, err := db.Engine().Insert(pm)
		if err != nil {
			log.Printf("Failed to insert payment method %s: %v", pm.Currency, err)
			continue
		}
		fmt.Printf("Inserted payment method: %s (ID=%d)\n", pm.Currency, pm.ID)
	}

	fmt.Println("\n===== Seed completed! =====")
	fmt.Printf("Miners: %d\n", len(miners))
	fmt.Printf("Hosted miners: %d\n", len(hostedMiners))
	fmt.Printf("Direct miners: %d\n", len(directMiners))
	fmt.Printf("Payment methods: %d\n", len(paymentMethods))
}

func seedAdmin() {
	email := "admin@abchash.com"
	username := "admin"
	password := "admin123456"

	existing := new(admin.Admin)
	has, _ := db.Engine().Where("email = ?", email).Get(existing)
	if has {
		fmt.Printf("Admin already exists: %s (ID=%d), skipping.\n", email, existing.ID)
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Failed to hash admin password: %v", err)
		return
	}

	a := &admin.Admin{
		Username:     username,
		Email:        email,
		PasswordHash: string(hashed),
		Status:       "active",
	}
	_, err = db.Engine().Insert(a)
	if err != nil {
		log.Printf("Failed to insert admin: %v", err)
		return
	}
	fmt.Printf("Inserted default admin: %s / %s (ID=%d)\n", email, password, a.ID)
}
