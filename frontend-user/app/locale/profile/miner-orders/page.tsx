'use client'

import { useTranslations } from 'next-intl'
import styles from './page.module.css'

interface MinerOrder {
  id: string
  name: string
  purchaseDate: string
  warrantyEnd: string
  channel: string
  region: string
  afterSale: string
  status: 'running' | 'warning' | 'error'
  statusText: string
}

export default function MinerOrdersPage() {
  const t = useTranslations('minerOrders')

  const minerOrders: MinerOrder[] = Array.from({ length: 12 }, (_, i) => ({
    id: String(i + 1),
    name: ['VolcMiner D1', 'VolcMiner D1Mini Pre', 'VolcMiner D1 Hydro', 'VolcMiner D3'][i % 4],
    purchaseDate: 'Oct 25, 2025',
    warrantyEnd: 'Oct 24, 2026',
    channel: t('officialChannel'),
    region: t('middleEast'),
    afterSale: t('none'),
    status: 'running',
    statusText: t('normalRunning'),
  }))

  const getStatusDotClass = (status: MinerOrder['status']) => {
    switch (status) {
      case 'running':
        return styles.statusDot
      case 'warning':
        return `${styles.statusDot} ${styles.statusDotWarning}`
      case 'error':
        return `${styles.statusDot} ${styles.statusDotError}`
      default:
        return styles.statusDot
    }
  }

  return (
    <div className={styles.page}>
      <div className={styles.breadcrumb}>
        <span className={styles.breadcrumbLink}>{t('breadcrumb')}</span>
        <span className={styles.breadcrumbCurrent}>{t('breadcrumbCurrent')}</span>
      </div>

      <div className={styles.tableWrapper}>
        <div className={styles.tableScroll}>
          <table className={styles.table}>
            <thead>
              <tr>
                <th>{t('assetDetails')}</th>
                <th>{t('purchaseDate')}</th>
                <th>{t('warrantyPeriod')}</th>
                <th>{t('purchaseChannel')}</th>
                <th>{t('hostingRegion')}</th>
                <th>{t('afterSaleRecord')}</th>
                <th>{t('runningStatus')}</th>
                <th>{t('actions')}</th>
              </tr>
            </thead>
            <tbody>
              {minerOrders.map((order) => (
                <tr key={order.id}>
                  <td>{order.name}</td>
                  <td>{order.purchaseDate}</td>
                  <td>{order.warrantyEnd}</td>
                  <td>
                    <span className={styles.channelTag}>{order.channel}</span>
                  </td>
                  <td>{order.region}</td>
                  <td>{order.afterSale}</td>
                  <td>
                    <div className={styles.statusCell}>
                      <span className={getStatusDotClass(order.status)} />
                      <span className={styles.statusText}>{order.statusText}</span>
                    </div>
                  </td>
                  <td>
                    <button className={styles.actionBtn}>
                      <span className={styles.actionIcon}>⚙</span>
                      {t('configureMiner')}
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}
