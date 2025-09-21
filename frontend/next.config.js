/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  swcMinify: true,
  output: 'export', // 启用静态导出
  trailingSlash: true, // 添加尾部斜杠
  images: {
    unoptimized: true, // 静态导出时禁用图片优化
  },
  env: {
    NEXT_PUBLIC_API_URL: process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080',
  },
  // 静态导出模式下不支持 rewrites
  // async rewrites() {
  //   return [
  //     {
  //       source: '/api/:path*',
  //       destination: `${process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'}/api/:path*`,
  //     },
  //   ]
  // },
}

module.exports = nextConfig
