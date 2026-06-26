package mailer

import (
	"bytes"
	"fmt"
	"html/template"
)

const baseLayout = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{{.Subject}}</title>
<!--[if mso]><noscript><xml><o:OfficeDocumentSettings><o:PixelsPerInch>96</o:PixelsPerInch></o:OfficeDocumentSettings></xml></noscript><![endif]-->
<style>
body { margin: 0; padding: 0; background-color: #0d0d14; font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif; }
.wrapper { width: 100%; background-color: #0d0d14; padding: 40px 0; }
.container { max-width: 560px; margin: 0 auto; }
.card { background: #16161f; border-radius: 16px; overflow: hidden; border: 1px solid rgba(255,255,255,0.06); }
.logo-bar { padding: 32px 40px 24px; text-align: center; }
.logo-bar .logo { font-size: 28px; font-weight: 700; color: #ffffff; letter-spacing: 1px; }
.logo-bar .logo span { color: #6366f1; }
.divider { height: 1px; background: linear-gradient(90deg, transparent, rgba(99,102,241,0.4), transparent); margin: 0 40px; }
.content { padding: 32px 40px 40px; }
.content h2 { color: #ffffff; font-size: 22px; font-weight: 600; margin: 0 0 12px; }
.content p { color: #a1a1aa; font-size: 15px; line-height: 1.7; margin: 0 0 16px; }
.code-box { background: linear-gradient(135deg, rgba(99,102,241,0.12), rgba(139,92,246,0.08)); border: 1px solid rgba(99,102,241,0.25); border-radius: 12px; padding: 24px; margin: 24px 0; text-align: center; }
.code-text { font-size: 36px; letter-spacing: 10px; font-weight: 700; color: #818cf8; font-family: 'SF Mono', 'Fira Code', 'Courier New', monospace; }
.info-card { background: rgba(255,255,255,0.03); border: 1px solid rgba(255,255,255,0.06); border-radius: 12px; padding: 20px 24px; margin: 24px 0; }
.info-row { display: flex; justify-content: space-between; padding: 8px 0; border-bottom: 1px solid rgba(255,255,255,0.04); }
.info-row:last-child { border-bottom: none; }
.info-label { color: #71717a; font-size: 14px; }
.info-value { color: #e4e4e7; font-size: 14px; font-weight: 500; }
.highlight-value { color: #818cf8; font-weight: 600; }
.warning-box { background: rgba(245,158,11,0.08); border: 1px solid rgba(245,158,11,0.2); border-radius: 12px; padding: 16px 20px; margin: 20px 0; }
.warning-box p { color: #fbbf24; margin: 0; font-size: 14px; }
.alert-box { background: rgba(239,68,68,0.08); border: 1px solid rgba(239,68,68,0.2); border-radius: 12px; padding: 16px 20px; margin: 20px 0; }
.alert-box p { color: #f87171; margin: 0; font-size: 14px; }
.success-box { background: rgba(34,197,94,0.08); border: 1px solid rgba(34,197,94,0.2); border-radius: 12px; padding: 16px 20px; margin: 20px 0; }
.success-box p { color: #4ade80; margin: 0; font-size: 14px; }
.note { color: #52525b; font-size: 13px; line-height: 1.6; margin: 20px 0 0; }
.footer { padding: 24px 40px; text-align: center; }
.footer p { color: #3f3f46; font-size: 12px; margin: 0 0 4px; line-height: 1.6; }
.footer a { color: #6366f1; text-decoration: none; }
</style>
</head>
<body>
<div class="wrapper">
<div class="container">
<div class="card">
<div class="logo-bar"><div class="logo">ABC<span>Hash</span></div></div>
<div class="divider"></div>
<div class="content">{{.Content}}</div>
<div class="footer">
<p>This is an automated message from ABCHash. Please do not reply.</p>
<p>&copy; 2025 ABCHash Cloud Mining Platform. All rights reserved.</p>
</div>
</div>
</div>
</div>
</body>
</html>`

func render(subject, content string) string {
	tmpl, err := template.New("email").Parse(baseLayout)
	if err != nil {
		return content
	}
	var buf bytes.Buffer
	_ = tmpl.Execute(&buf, map[string]template.HTML{
		"Subject": template.HTML(subject),
		"Content": template.HTML(content),
	})
	return buf.String()
}

// ========== Verification & Auth ==========

func VerificationCodeEmail(code string) (subject, body string) {
	subject = "ABCHash - Email Verification Code"
	content := fmt.Sprintf(`
<h2>Email Verification</h2>
<p>Please use the following code to complete your verification. This code is valid for <strong style="color:#e4e4e7">10 minutes</strong>.</p>
<div class="code-box"><div class="code-text">%s</div></div>
<div class="warning-box"><p>If you did not request this code, please ignore this email. Never share your code with anyone.</p></div>
<p class="note">For security reasons, this code can only be used once. If the code expires, you can request a new one.</p>`, code)
	body = render(subject, content)
	return
}

func PasswordResetEmail(code string) (subject, body string) {
	subject = "ABCHash - Password Reset"
	content := fmt.Sprintf(`
<h2>Password Reset Request</h2>
<p>We received a request to reset your account password. Use the code below to proceed.</p>
<div class="code-box"><div class="code-text">%s</div></div>
<div class="warning-box"><p>If you did not request a password reset, your account may be at risk. Please change your password immediately and contact support.</p></div>
<p class="note">This code is valid for 10 minutes and can only be used once.</p>`, code)
	body = render(subject, content)
	return
}

// ========== Orders ==========

func OrderPaidEmail(orderNo string, amount float64, currency string) (subject, body string) {
	subject = "ABCHash - Payment Confirmed"
	content := fmt.Sprintf(`
<h2>Payment Confirmed</h2>
<p>Your payment has been successfully verified and confirmed.</p>
<div class="info-card">
<table width="100%%" cellpadding="0" cellspacing="0" border="0">
<tr><td style="padding:8px 0;color:#71717a;font-size:14px">Order No</td><td style="padding:8px 0;color:#e4e4e7;font-size:14px;font-weight:500;text-align:right">%s</td></tr>
<tr><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#71717a;font-size:14px">Amount</td><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#818cf8;font-size:14px;font-weight:600;text-align:right">%.2f %s</td></tr>
<tr><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#71717a;font-size:14px">Status</td><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#4ade80;font-size:14px;font-weight:500;text-align:right">Paid</td></tr>
</table>
</div>
<div class="success-box"><p>Your order is now being processed. You will be notified when there are updates.</p></div>`, orderNo, amount, currency)
	body = render(subject, content)
	return
}

func OrderShippedEmail(orderNo, trackingNo, company string) (subject, body string) {
	subject = "ABCHash - Order Shipped"
	content := fmt.Sprintf(`
<h2>Your Order Has Been Shipped</h2>
<p>Great news! Your order is on its way.</p>
<div class="info-card">
<table width="100%%" cellpadding="0" cellspacing="0" border="0">
<tr><td style="padding:8px 0;color:#71717a;font-size:14px">Order No</td><td style="padding:8px 0;color:#e4e4e7;font-size:14px;font-weight:500;text-align:right">%s</td></tr>
<tr><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#71717a;font-size:14px">Carrier</td><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#e4e4e7;font-size:14px;font-weight:500;text-align:right">%s</td></tr>
<tr><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#71717a;font-size:14px">Tracking No</td><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#818cf8;font-size:14px;font-weight:600;text-align:right">%s</td></tr>
</table>
</div>
<p class="note">You can track your shipment using the tracking number above. Delivery times may vary by region.</p>`, orderNo, company, trackingNo)
	body = render(subject, content)
	return
}

// ========== Electricity ==========

func ElectricityLowEmail(balance float64) (subject, body string) {
	subject = "ABCHash - Low Electricity Balance"
	content := fmt.Sprintf(`
<h2>Low Electricity Balance Warning</h2>
<p>Your electricity account balance is running low. Mining services may be suspended if the balance is insufficient.</p>
<div class="info-card">
<table width="100%%" cellpadding="0" cellspacing="0" border="0">
<tr><td style="padding:8px 0;color:#71717a;font-size:14px">Current Balance</td><td style="padding:8px 0;color:#fbbf24;font-size:18px;font-weight:700;text-align:right">$%.2f</td></tr>
</table>
</div>
<div class="alert-box"><p>Please recharge your electricity account as soon as possible to avoid service interruption.</p></div>`, balance)
	body = render(subject, content)
	return
}

func ElectricityDeductedEmail(amount, remaining float64) (subject, body string) {
	subject = "ABCHash - Daily Electricity Deduction"
	content := fmt.Sprintf(`
<h2>Daily Electricity Fee Deducted</h2>
<p>Your daily electricity fee has been automatically deducted from your account.</p>
<div class="info-card">
<table width="100%%" cellpadding="0" cellspacing="0" border="0">
<tr><td style="padding:8px 0;color:#71717a;font-size:14px">Deducted</td><td style="padding:8px 0;color:#f87171;font-size:14px;font-weight:600;text-align:right">-$%.2f</td></tr>
<tr><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#71717a;font-size:14px">Remaining</td><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#e4e4e7;font-size:16px;font-weight:600;text-align:right">$%.2f</td></tr>
</table>
</div>`, amount, remaining)
	body = render(subject, content)
	return
}

// ========== Mining ==========

func ContractSuspendedEmail(contractNo string) (subject, body string) {
	subject = "ABCHash - Mining Contract Suspended"
	content := fmt.Sprintf(`
<h2>Mining Contract Suspended</h2>
<p>Your mining contract has been suspended due to insufficient electricity balance.</p>
<div class="info-card">
<table width="100%%" cellpadding="0" cellspacing="0" border="0">
<tr><td style="padding:8px 0;color:#71717a;font-size:14px">Contract No</td><td style="padding:8px 0;color:#e4e4e7;font-size:14px;font-weight:500;text-align:right">%s</td></tr>
<tr><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#71717a;font-size:14px">Status</td><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#fbbf24;font-size:14px;font-weight:500;text-align:right">Suspended</td></tr>
</table>
</div>
<div class="alert-box"><p>Please recharge your electricity account to resume mining operations. Your miners will resume automatically once the balance is sufficient.</p></div>`, contractNo)
	body = render(subject, content)
	return
}

func ContractActivatedEmail(contractNo, resourceNo, minerName string) (subject, body string) {
	subject = "ABCHash - Mining Contract Activated"
	content := fmt.Sprintf(`
<h2>Mining Contract Activated</h2>
<p>Great news! Your mining contract has been activated and your miner is now online.</p>
<div class="info-card">
<table width="100%%%%" cellpadding="0" cellspacing="0" border="0">
<tr><td style="padding:8px 0;color:#71717a;font-size:14px">Contract No</td><td style="padding:8px 0;color:#e4e4e7;font-size:14px;font-weight:500;text-align:right">%s</td></tr>
<tr><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#71717a;font-size:14px">Miner</td><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#e4e4e7;font-size:14px;font-weight:500;text-align:right">%s</td></tr>
<tr><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#71717a;font-size:14px">Resource No</td><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#818cf8;font-size:14px;font-weight:600;text-align:right">%s</td></tr>
<tr><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#71717a;font-size:14px">Status</td><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#4ade80;font-size:14px;font-weight:500;text-align:right">Active</td></tr>
</table>
</div>
<div class="success-box"><p>You can now configure your mining strategy and monitor performance in your dashboard.</p></div>`, contractNo, minerName, resourceNo)
	body = render(subject, content)
	return
}

func ContractExpiredEmail(contractNo string) (subject, body string) {
	subject = "ABCHash - Mining Contract Expired"
	content := fmt.Sprintf(`
<h2>Mining Contract Expired</h2>
<p>Your mining contract has reached its end date and has been expired. The associated miner has been stopped.</p>
<div class="info-card">
<table width="100%%%%" cellpadding="0" cellspacing="0" border="0">
<tr><td style="padding:8px 0;color:#71717a;font-size:14px">Contract No</td><td style="padding:8px 0;color:#e4e4e7;font-size:14px;font-weight:500;text-align:right">%s</td></tr>
<tr><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#71717a;font-size:14px">Status</td><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#f87171;font-size:14px;font-weight:500;text-align:right">Expired</td></tr>
</table>
</div>
<p class="note">If you wish to continue mining, please purchase a new contract from our platform.</p>`, contractNo)
	body = render(subject, content)
	return
}

func MinerOfflineEmail(minerNo, ip string) (subject, body string) {
	subject = "ABCHash - Miner Offline Alert"
	content := fmt.Sprintf(`
<h2>Miner Offline Alert</h2>
<p>One of your miners appears to be offline. Our team has been notified and is investigating.</p>
<div class="info-card">
<table width="100%%" cellpadding="0" cellspacing="0" border="0">
<tr><td style="padding:8px 0;color:#71717a;font-size:14px">Miner ID</td><td style="padding:8px 0;color:#e4e4e7;font-size:14px;font-weight:500;text-align:right">%s</td></tr>
<tr><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#71717a;font-size:14px">IP Address</td><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#e4e4e7;font-size:14px;font-weight:500;text-align:right">%s</td></tr>
<tr><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#71717a;font-size:14px">Status</td><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#f87171;font-size:14px;font-weight:500;text-align:right">Offline</td></tr>
</table>
</div>
<p class="note">No action is required from you at this time. We will notify you once the issue is resolved.</p>`, minerNo, ip)
	body = render(subject, content)
	return
}

// ========== Electricity Recharge ==========

func ElectricityRechargeConfirmedEmail(orderNo string, amount, bonus, credited float64) (subject, body string) {
	subject = "ABCHash - Electricity Recharge Confirmed"
	content := fmt.Sprintf(`
<h2>Electricity Recharge Confirmed</h2>
<p>Your electricity recharge has been successfully processed.</p>
<div class="info-card">
<table width="100%%" cellpadding="0" cellspacing="0" border="0">
<tr><td style="padding:8px 0;color:#71717a;font-size:14px">Order No</td><td style="padding:8px 0;color:#e4e4e7;font-size:14px;font-weight:500;text-align:right">%s</td></tr>
<tr><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#71717a;font-size:14px">Recharge Amount</td><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#e4e4e7;font-size:14px;font-weight:500;text-align:right">$%.2f</td></tr>
<tr><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#71717a;font-size:14px">Bonus</td><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#4ade80;font-size:14px;font-weight:600;text-align:right">+$%.2f</td></tr>
<tr><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#71717a;font-size:14px">Total Credited</td><td style="padding:8px 0;border-top:1px solid rgba(255,255,255,0.04);color:#818cf8;font-size:16px;font-weight:700;text-align:right">$%.2f</td></tr>
</table>
</div>
<div class="success-box"><p>Your electricity balance has been updated. Thank you for your recharge!</p></div>`, orderNo, amount, bonus, credited)
	body = render(subject, content)
	return
}

// ========== Welcome ==========

func WelcomeEmail(username string) (subject, body string) {
	subject = "Welcome to ABCHash"
	content := fmt.Sprintf(`
<h2>Welcome to ABCHash!</h2>
<p>Hi <strong style="color:#e4e4e7">%s</strong>, your account has been created successfully.</p>
<p>ABCHash is a professional cloud mining platform offering hosted and direct mining solutions. Here's what you can do:</p>
<div class="info-card">
<table width="100%%" cellpadding="0" cellspacing="0" border="0">
<tr><td style="padding:10px 0;color:#818cf8;font-size:14px;font-weight:600">Browse Miners</td><td style="padding:10px 0;color:#a1a1aa;font-size:14px;text-align:right">Explore our latest mining hardware</td></tr>
<tr><td style="padding:10px 0;border-top:1px solid rgba(255,255,255,0.04);color:#818cf8;font-size:14px;font-weight:600">Place Orders</td><td style="padding:10px 0;border-top:1px solid rgba(255,255,255,0.04);color:#a1a1aa;font-size:14px;text-align:right">Purchase hosted or direct miners</td></tr>
<tr><td style="padding:10px 0;border-top:1px solid rgba(255,255,255,0.04);color:#818cf8;font-size:14px;font-weight:600">Start Mining</td><td style="padding:10px 0;border-top:1px solid rgba(255,255,255,0.04);color:#a1a1aa;font-size:14px;text-align:right">Earn crypto with zero hassle</td></tr>
</table>
</div>
<p class="note">If you have any questions, feel free to contact our support team.</p>`, username)
	body = render(subject, content)
	return
}
