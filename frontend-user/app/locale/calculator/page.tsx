'use client'

import { useState, useEffect, useCallback } from 'react'
import Image from 'next/image'
import { useTranslations } from 'next-intl'
import styles from './page.module.css'
import { profitabilityApi } from '@/lib/api'

interface MinerOption {
  id: number
  name: string
  hashrate: string
  power: string
  algorithm: string
  currency: string
}

interface EstimateResult {
  miner_name: string
  hashrate: string
  power: string
  coin: string
  algorithm: string
  quantity: number
  daily_income_coin: number
  daily_income_usd: number
  total_income_coin: number
  total_income_usd: number
  daily_income_doge: number
  daily_income_doge_usd: number
  doge_price: number
  daily_total_income_usd: number
  daily_elec_cost: number
  total_elec_cost: number
  daily_hosting_fee: number
  total_hosting_fee: number
  daily_profit_usd: number
  total_profit_usd: number
  daily_profit_rate: number
  monthly_profit_usd: number
  monthly_profit_rate: number
  roi_days: number
  coin_price: number
  elec_price: number
  network_difficulty: number
  days: number
}

export default function CalculatorPage() {
  const t = useTranslations('calculator')

  const [miners, setMiners] = useState<MinerOption[]>([])
  const [loadingMiners, setLoadingMiners] = useState(true)
  const [loadError, setLoadError] = useState('')

  const [currency, setCurrency] = useState('USD')
  const [electricityRate, setElectricityRate] = useState('0.078')
  const [selectedMinerId, setSelectedMinerId] = useState<number>(0)
  const [quantity, setQuantity] = useState(1)

  const [calculating, setCalculating] = useState(false)
  const [result, setResult] = useState<EstimateResult | null>(null)
  const [calcError, setCalcError] = useState('')

  useEffect(() => {
    profitabilityApi.getMiners()
      .then(res => {
        const list: MinerOption[] = res.data?.data || []
        setMiners(list)
        if (list.length > 0) {
          setSelectedMinerId(list[0].id)
        }
      })
      .catch(() => setLoadError(t('loadError')))
      .finally(() => setLoadingMiners(false))
  }, [])

  const handleCalculate = useCallback(async () => {
    if (!selectedMinerId || calculating) return
    setCalculating(true)
    setCalcError('')
    try {
      const parsedElec = parseFloat(electricityRate)
      const res = await profitabilityApi.estimate({
        miner_id: selectedMinerId,
        quantity,
        elec_price: isNaN(parsedElec) ? 0 : Math.max(0, parsedElec),
      })
      setResult(res.data?.data || null)
    } catch {
      setCalcError(t('calcError'))
    } finally {
      setCalculating(false)
    }
  }, [selectedMinerId, quantity, electricityRate, calculating, t])

  const handleQuantityChange = (delta: number) => {
    setQuantity(prev => Math.max(1, prev + delta))
  }

  const formatCoin = (value: number) => value.toFixed(8)
  const formatDoge = (value: number) => value.toFixed(2)
  const formatUSD = (value: number) => value.toFixed(2)
  const formatRate = (value: number) => `${value >= 0 ? '+' : ''}${value.toFixed(2)}%`

  const weeklyMultiplier = 7
  const monthlyMultiplier = 30

  return (
    <div className={styles.page}>
      {/* Banner */}
      <div className={styles.banner}>
        <div className={styles.bannerContent}>
          <h1 className={styles.bannerTitle}>{t('bannerTitle')}</h1>
          <p className={styles.bannerSubtitle}>{t('bannerSubtitle')}</p>
        </div>
        <div className={styles.bannerImageWrapper}>
          <Image
            src="/images/calculator/miner-banner.png"
            alt="Miner"
            width={445}
            height={301}
            className={styles.bannerImage}
            priority
          />
        </div>
      </div>

      {/* Calculator Card */}
      <div className={styles.calculatorSection}>
        <div className={styles.calculatorCard}>
          <div className={styles.cardTitle}>
            <span className={styles.cardTitleText}>{t('cardTitle')}</span>
          </div>

          {loadingMiners ? (
            <div className={styles.loadingContainer}>{t('loading')}</div>
          ) : loadError ? (
            <div className={styles.errorContainer}>{loadError}</div>
          ) : miners.length === 0 ? (
            <div className={styles.loadingContainer}>{t('noMiners')}</div>
          ) : (
            <>
              <div className={styles.calculatorForm}>
                {/* 货币和电费 */}
                <div className={styles.formRow}>
                  <div className={styles.inlineField}>
                    <span className={styles.inlineLabel}>{t('currency')}</span>
                    <span className={styles.inlineDivider}></span>
                    <span className={styles.inlineIcon}>💰</span>
                    <select
                      className={styles.inlineSelect}
                      value={currency}
                      onChange={(e) => setCurrency(e.target.value)}
                    >
                      <option value="USD">USD - $</option>
                    </select>
                  </div>

                  <div className={styles.inlineField}>
                    <span className={styles.inlineLabel}>{t('electricityRate')}</span>
                    <span className={styles.inlineDivider}></span>
                    <span className={styles.inlineIcon}>⚡</span>
                    <input
                      type="text"
                      className={styles.inlineInput}
                      value={electricityRate}
                      onChange={(e) => setElectricityRate(e.target.value)}
                    />
                    <span className={styles.inlineUnit}>USD{t('electricityUnit')}</span>
                  </div>
                </div>

                {/* 设备选择 */}
                <div className={styles.deviceRow}>
                  <div className={styles.deviceField}>
                    <span className={styles.inlineLabel}>{t('device')}</span>
                    <span className={styles.inlineDivider}></span>
                    <span className={styles.inlineIcon}>🖥️</span>
                    <select
                      className={styles.inlineSelect}
                      value={selectedMinerId}
                      onChange={(e) => setSelectedMinerId(Number(e.target.value))}
                    >
                      {miners.map(m => (
                        <option key={m.id} value={m.id}>
                          {m.name} ({m.hashrate} | {m.power})
                        </option>
                      ))}
                    </select>
                  </div>

                  <div className={styles.quantityGroup}>
                    <button
                      className={styles.quantityButton}
                      onClick={() => handleQuantityChange(-1)}
                    >
                      −
                    </button>
                    <span className={styles.quantityValue}>{quantity}</span>
                    <button
                      className={styles.quantityButton}
                      onClick={() => handleQuantityChange(1)}
                    >
                      +
                    </button>
                  </div>
                </div>

                {/* 计算按钮 */}
                <button
                  className={styles.calculateButton}
                  onClick={handleCalculate}
                  disabled={calculating}
                >
                  {calculating ? t('calculating') : t('calculate')}
                </button>

                {calcError && <div className={styles.errorContainer}>{calcError}</div>}
              </div>

              {/* 装饰图片 */}
              <div className={styles.decorationWrapper}>
                <Image
                  src="/images/calculator/coins-decoration.png"
                  alt="Decoration"
                  width={300}
                  height={300}
                  className={styles.decorationImage}
                />
              </div>

              {/* 结果区域 */}
              {result && (
                <>
                  <div className={styles.divider}></div>
                  <div className={styles.resultSection}>
                    <h2 className={styles.deviceName}>{result.miner_name}</h2>
                    <p className={styles.resultLabel}>
                      {t('yourDevice')}<span className={styles.resultHighlight}>{t('profitPrediction')}</span>{t('profitPredictionLabel')}
                    </p>
                    <p className={styles.resultValue}>
                      {formatUSD(result.daily_profit_usd)} USD
                      <span className={styles.resultUnit}>{t('perDay')}</span>
                    </p>
                    <p className={styles.resultNote}>
                      {t('noteDouble', {
                        ltcPrice: result.coin_price.toLocaleString(),
                        dogePrice: result.doge_price?.toFixed(4) || '0',
                      })}
                    </p>

                    {/* 收益表格 */}
                    <div className={styles.earningsCard}>
                      <div className={styles.earningsHeader}>
                        <p className={styles.earningsHeaderText}>{t('recentEarnings')}</p>
                      </div>
                      <div className={styles.earningsTableWrapper}>
                        <div className={styles.earningsTable}>
                          <div className={styles.tableHeader}>
                            <div className={styles.tableHeaderCell}></div>
                            <div className={styles.tableHeaderCell}>{t('day1')}</div>
                            <div className={styles.tableHeaderCell}>{t('week1')}</div>
                            <div className={styles.tableHeaderCell}>{t('month1')}</div>
                          </div>

                          {/* LTC 收入行 */}
                          <div className={styles.tableRow}>
                            <div className={`${styles.tableCell} ${styles.tableCellLabel}`}>{t('incomeLTC')}</div>
                            <div className={styles.tableCell}>
                              <span className={styles.btcValue}>{formatCoin(result.daily_income_coin)} LTC</span>
                              <span className={styles.cnyValue}>{formatUSD(result.daily_income_usd)} USD</span>
                            </div>
                            <div className={styles.tableCell}>
                              <span className={styles.btcValue}>{formatCoin(result.daily_income_coin * weeklyMultiplier)} LTC</span>
                              <span className={styles.cnyValue}>{formatUSD(result.daily_income_usd * weeklyMultiplier)} USD</span>
                            </div>
                            <div className={styles.tableCell}>
                              <span className={styles.btcValue}>{formatCoin(result.daily_income_coin * monthlyMultiplier)} LTC</span>
                              <span className={styles.cnyValue}>{formatUSD(result.daily_income_usd * monthlyMultiplier)} USD</span>
                            </div>
                          </div>

                          {/* DOGE 收入行 */}
                          {result.daily_income_doge > 0 && (
                            <div className={styles.tableRow}>
                              <div className={`${styles.tableCell} ${styles.tableCellLabel}`}>{t('incomeDOGE')}</div>
                              <div className={styles.tableCell}>
                                <span className={styles.btcValue}>{formatDoge(result.daily_income_doge)} DOGE</span>
                                <span className={styles.cnyValue}>{formatUSD(result.daily_income_doge_usd)} USD</span>
                              </div>
                              <div className={styles.tableCell}>
                                <span className={styles.btcValue}>{formatDoge(result.daily_income_doge * weeklyMultiplier)} DOGE</span>
                                <span className={styles.cnyValue}>{formatUSD(result.daily_income_doge_usd * weeklyMultiplier)} USD</span>
                              </div>
                              <div className={styles.tableCell}>
                                <span className={styles.btcValue}>{formatDoge(result.daily_income_doge * monthlyMultiplier)} DOGE</span>
                                <span className={styles.cnyValue}>{formatUSD(result.daily_income_doge_usd * monthlyMultiplier)} USD</span>
                              </div>
                            </div>
                          )}

                          {/* 合计收入行 */}
                          <div className={styles.tableRow}>
                            <div className={`${styles.tableCell} ${styles.tableCellLabel}`}>{t('incomeTotal')}</div>
                            <div className={styles.tableCell}>
                              <span className={styles.btcValue}>{formatUSD(result.daily_total_income_usd)} USD</span>
                            </div>
                            <div className={styles.tableCell}>
                              <span className={styles.btcValue}>{formatUSD(result.daily_total_income_usd * weeklyMultiplier)} USD</span>
                            </div>
                            <div className={styles.tableCell}>
                              <span className={styles.btcValue}>{formatUSD(result.daily_total_income_usd * monthlyMultiplier)} USD</span>
                            </div>
                          </div>

                          {/* 电费成本行 */}
                          <div className={styles.tableRow}>
                            <div className={`${styles.tableCell} ${styles.tableCellLabel}`}>{t('cost')}</div>
                            <div className={styles.tableCell}>
                              <span className={styles.btcValue}>{formatUSD(result.daily_elec_cost)} USD</span>
                            </div>
                            <div className={styles.tableCell}>
                              <span className={styles.btcValue}>{formatUSD(result.daily_elec_cost * weeklyMultiplier)} USD</span>
                            </div>
                            <div className={styles.tableCell}>
                              <span className={styles.btcValue}>{formatUSD(result.daily_elec_cost * monthlyMultiplier)} USD</span>
                            </div>
                          </div>

                          {/* 利润行 */}
                          <div className={styles.tableRow}>
                            <div className={`${styles.tableCell} ${styles.tableCellLabel}`}>{t('profit')}</div>
                            <div className={`${styles.tableCell} ${styles.tableCellProfit}`}>
                              <span className={styles.btcValue}>{formatUSD(result.daily_profit_usd)} USD</span>
                            </div>
                            <div className={`${styles.tableCell} ${styles.tableCellProfit}`}>
                              <span className={styles.btcValue}>{formatUSD(result.daily_profit_usd * weeklyMultiplier)} USD</span>
                            </div>
                            <div className={`${styles.tableCell} ${styles.tableCellProfit}`}>
                              <span className={styles.btcValue}>{formatUSD(result.monthly_profit_usd)} USD</span>
                            </div>
                          </div>

                          {/* 收益率行 */}
                          <div className={styles.tableRow}>
                            <div className={`${styles.tableCell} ${styles.tableCellLabel}`}>{t('profitRate')}</div>
                            <div className={`${styles.tableCell} ${styles.tableCellRate}`}>
                              {formatRate(result.daily_profit_rate)}
                            </div>
                            <div className={`${styles.tableCell} ${styles.tableCellRate}`}>
                              {formatRate(result.daily_profit_rate)}
                            </div>
                            <div className={`${styles.tableCell} ${styles.tableCellRate}`}>
                              {formatRate(result.monthly_profit_rate)}
                            </div>
                          </div>
                        </div>
                      </div>
                    </div>
                    <div className={styles.note}>{t('bottomNote')}</div>
                  </div>
                </>
              )}
            </>
          )}
        </div>
      </div>
    </div>
  )
}
