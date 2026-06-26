import React from 'react';
import styles from './Alert.module.css';

// 定义组件接收的 props 类型
interface AlertProps {
  message: string;
  title?: string;
  onClose: () => void;
}

const Alert: React.FC<AlertProps> = ({ message, title, onClose }) => {
  // 如果没有消息，就不渲染任何东西
  if (!message) {
    return null;
  }

  return (
    <div className={styles.modalOverlay} onClick={onClose}>
        <div className={styles.modal} onClick={(e) => e.stopPropagation()}>
            <button className={styles.modalClose} onClick={onClose}>
                ✕
            </button>
            {title && (
                <h2 className={styles.modalTitle}>
                    {title}
                </h2>
            )}
            <p className={styles.modalDesc}>{message}</p>
        </div>
    </div>
  );
};

export default Alert;