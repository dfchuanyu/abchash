const createNextIntlPlugin = require('next-intl/plugin');

const withNextIntl = createNextIntlPlugin('./i18n/request.ts');

/** @type {import('next').NextConfig} */
const nextConfig = {
  output: 'standalone',
  reactStrictMode: true,
  typescript: {
    // 开发阶段暂时跳过 TS 类型检查，后续逐步修复
    ignoreBuildErrors: true,
  },
  eslint: {
    ignoreDuringBuilds: true,
  },
  transpilePackages: [
    'antd',
    '@ant-design/icons',
    '@ant-design/pro-components',
    'rc-util',
    'rc-pagination',
    'rc-picker',
  ],
  images: {
    unoptimized: true,
  },
  async rewrites() {
    return [
      {
        source: '/uploads/:path*',
        destination: 'http://backend:8080/uploads/:path*',
      },
    ]
  },
}

module.exports = withNextIntl(nextConfig)
