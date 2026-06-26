package router

import (
	"net/http"

	"cloud-platform/backend/internal/farm"
	"cloud-platform/backend/internal/modules/admin"
	"cloud-platform/backend/internal/modules/auth"
	"cloud-platform/backend/internal/modules/banner"
	"cloud-platform/backend/internal/modules/billing"
	"cloud-platform/backend/internal/modules/channel"
	"cloud-platform/backend/internal/modules/contract"
	"cloud-platform/backend/internal/modules/coupon"
	"cloud-platform/backend/internal/modules/deposit"
	"cloud-platform/backend/internal/modules/instalment"
	"cloud-platform/backend/internal/modules/kyc"
	"cloud-platform/backend/internal/modules/miner"
	"cloud-platform/backend/internal/modules/order"
	"cloud-platform/backend/internal/modules/payment"
	"cloud-platform/backend/internal/modules/profitability"
	"cloud-platform/backend/internal/modules/rental"
	"cloud-platform/backend/internal/modules/shipping"
	"cloud-platform/backend/internal/modules/site_config"
	"cloud-platform/backend/internal/modules/strategy"
	"cloud-platform/backend/internal/modules/user"
	"cloud-platform/backend/internal/modules/wallet"
	"cloud-platform/backend/internal/shared/config"
	"cloud-platform/backend/internal/shared/exchange"
	"cloud-platform/backend/internal/transport/http/middleware"
	"github.com/gin-gonic/gin"
)

// Setup creates and configures the router
func Setup(cfg *config.Config) *gin.Engine {
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	// Global middleware
	r.Use(gin.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.CORS())
	r.Use(middleware.RequestID())

	// Health check
	r.GET("/health", healthCheck)

	// Static files for uploads (avatars, etc.)
	r.Static("/uploads", "./uploads")

	// API v1
	v1 := r.Group("/api/v1")
	{
		// ===== 公开路由（无需认证） =====

		// 前台用户认证
		authRoutes := v1.Group("/auth")
		auth.RegisterRoutes(authRoutes)
		auth.RegisterOAuthRoutes(authRoutes)

		// 公开矿机信息（前台展示，过滤下架商品）
		minerRoutes := v1.Group("/miners")
		miner.RegisterRoutes(minerRoutes)

		// 租赁矿机（公开查询）
		rental.RegisterRoutes(minerRoutes)

		// 收益计算/预估（公开）
		profitRoutes := v1.Group("/profitability")
		profitability.RegisterRoutes(profitRoutes)

		// 站点配置（公开查询）
		siteConfigRoutes := v1.Group("/site-config")
		site_config.RegisterRoutes(siteConfigRoutes)

		// 支付方式（公开查询）
		paymentRoutes := v1.Group("")
		payment.RegisterRoutes(paymentRoutes)

		// 币种 & 矿池（公开查询）
		strategy.RegisterRoutes(v1)

		// 运费 & 国家（公开查询）
		shipping.RegisterRoutes(v1)

		// Banner（公开查询）
		banner.RegisterPublicRoutes(v1)

		// 汇率（公开查询）
		exchange.RegisterRoutes(v1)

		// ===== 前台用户路由（需要 JWT 认证） =====

		protected := v1.Group("")
		protected.Use(middleware.JWT(cfg.JWT))
		{
			// 需要认证的 auth 路由（logout / refresh）
			auth.RegisterProtectedAuthRoutes(protected)

			// 用户个人操作
			userRoutes := protected.Group("/users")
			user.RegisterRoutes(userRoutes)

			// 钱包
			walletRoutes := protected.Group("/wallet")
			wallet.RegisterRoutes(walletRoutes)

			// 账单
			billingRoutes := protected.Group("/billing")
			billing.RegisterRoutes(billingRoutes)

			// 电费
			electricityRoutes := billingRoutes.Group("/electricity")
			billing.RegisterElectricityRoutes(electricityRoutes)

			// 购物车、订单、地址
			orderRoutes := protected.Group("")
			order.RegisterRoutes(orderRoutes)

			// 优惠券（前台用户领取/使用）
			couponRoutes := protected.Group("/coupons")
			coupon.RegisterRoutes(couponRoutes)

			// 押金
			depositRoutes := protected.Group("/deposit")
			deposit.RegisterRoutes(depositRoutes)

			// 挖矿策略
			strategyRoutes := protected.Group("/strategies")
			strategy.RegisterProtectedRoutes(strategyRoutes)

			// KYC
			kycRoutes := protected.Group("/kyc")
			kyc.RegisterRoutes(kycRoutes)

			// 矿机合约
			contractRoutes := protected.Group("/contracts")
			contract.RegisterRoutes(contractRoutes)

			// 矿机分组
			contract.RegisterGroupRoutes(protected)

			// 登录历史
			userHistoryRoutes := protected.Group("/users")
			auth.RegisterLoginHistoryRoutes(userHistoryRoutes)

			// 分期付款
			instalment.RegisterRoutes(protected)
		}

		// ===== 后台管理路由（需要 JWT + admin 角色） =====

		// 管理员认证（公开，无需 JWT）
		adminAuthRoutes := v1.Group("/admin/auth")
		admin.RegisterAuthRoutes(adminAuthRoutes)

		// 管理后台（需要 JWT + admin role）
		adminRoutes := v1.Group("/admin")
		adminRoutes.Use(middleware.JWT(cfg.JWT))
		adminRoutes.Use(middleware.RequireRole("admin"))
		{
			// admin 模块：管理员管理、仪表盘、个人资料
			admin.RegisterRoutes(adminRoutes)

			// user 模块：前台用户管理（独立 handler，管理端可查看所有用户）
			adminUserRoutes := adminRoutes.Group("/users")
			user.RegisterAdminRoutes(adminUserRoutes)

			// miner 模块：矿机管理（独立 handler，管理端可查看含下架的所有商品）
			adminMinerRoutes := adminRoutes.Group("/miners")
			miner.RegisterAdminRoutes(adminMinerRoutes)

			// order 模块：订单管理
			order.RegisterAdminRoutes(adminRoutes)

			// coupon 模块：优惠券管理
			adminCouponRoutes := adminRoutes.Group("/coupons")
			coupon.RegisterAdminRoutes(adminCouponRoutes)

			// payment 模块：支付方式 & 钱包地址管理
			payment.RegisterAdminRoutes(adminRoutes)

			// deposit 模块：押金退还管理
			deposit.RegisterAdminRoutes(adminRoutes)

			// billing 模块：电费充值管理
			billing.RegisterElectricityAdminRoutes(adminRoutes)

			// site_config 模块：站点配置管理
			site_config.RegisterAdminRoutes(adminRoutes)

			// banner 模块：活动 Banner 管理
			banner.RegisterAdminRoutes(adminRoutes)

			// strategy 模块：币种 & 矿池管理
			strategy.RegisterAdminRoutes(adminRoutes)

			// sales batch 模块：销售批次管理
			miner.RegisterSalesBatchAdminRoutes(adminRoutes)

			// rental 模块：租赁矿机管理
			rental.RegisterAdminRoutes(adminRoutes)

			// shipping 模块：运费规则 & 国家管理
			shipping.RegisterAdminRoutes(adminRoutes)

			// instalment 模块：分期付款管理
			instalment.RegisterAdminRoutes(adminRoutes)

			// channel 模块：分销渠道管理
			channel.RegisterAdminRoutes(adminRoutes)

			// contract 模块：合约管理
			adminContractRoutes := adminRoutes.Group("/contracts")
			contract.RegisterAdminRoutes(adminContractRoutes)

			// wallet 模块：充值管理
			wallet.RegisterAdminRoutes(adminRoutes)

			// kyc 模块：实名认证审核
			kyc.RegisterAdminRoutes(adminRoutes)

			// 矿场管理（farm 模块）— 统一挂载到 /admin/farm 下
			farmAdminRoutes := adminRoutes.Group("/farm")
			farm.RegisterAdminRoutes(farmAdminRoutes)
		}

		// ===== Agent 路由（Agent Token 认证） =====
		agentRoutes := v1.Group("")
		agentRoutes.Use(farm.AgentTokenAuth())
		farm.RegisterAgentRoutes(agentRoutes)
	}

	return r
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "cloud-platform-api",
	})
}
