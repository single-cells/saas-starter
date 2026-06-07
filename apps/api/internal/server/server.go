package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/argon2"

	"saas-starter/apps/api/internal/auth"
	"saas-starter/apps/api/internal/config"
	"saas-starter/apps/api/internal/payment"
)

type Server struct {
	cfg             config.Config
	db              *pgxpool.Pool
	rdb             *redis.Client
	authProviders   *auth.Registry
	paymentProvider payment.Provider
}

type claims struct {
	UserID      string `json:"sub"`
	WorkspaceID string `json:"wid"`
	Role        string `json:"role"`
	jwt.RegisteredClaims
}

func New(cfg config.Config, db *pgxpool.Pool, rdb *redis.Client, authProviders *auth.Registry, paymentProvider payment.Provider) *Server {
	return &Server{cfg: cfg, db: db, rdb: rdb, authProviders: authProviders, paymentProvider: paymentProvider}
}

func (s *Server) Router() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), requestID(), cors(), gin.Logger())
	r.GET("/health/live", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/health/ready", s.ready)

	v1 := r.Group("/api/v1")
	v1.GET("/config", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"mode": s.cfg.Mode, "features": gin.H{
			"members":           s.cfg.Mode == "organization",
			"workspaceSwitcher": s.cfg.Mode == "organization",
			"billing":           true,
		}, "authProviders": append([]string{"local"}, s.authProviders.Names()...)})
	})
	v1.GET("/auth/oauth/providers", s.oauthProviders)
	v1.GET("/plans", s.listPlans)
	v1.POST("/auth/register", s.register)
	v1.POST("/auth/login", s.login)
	v1.POST("/auth/refresh", s.refresh)
	v1.POST("/auth/logout", s.logout)
	v1.POST("/auth/forgot-password", s.forgotPassword)
	v1.POST("/auth/reset-password", s.resetPassword)

	protected := v1.Group("")
	protected.Use(s.authenticate())
	protected.GET("/me", s.me)
	protected.PATCH("/me", s.updateMe)
	protected.GET("/workspaces", s.listWorkspaces)
	protected.POST("/workspaces/:id/select", s.selectWorkspace)
	protected.GET("/dashboard", s.dashboard)
	protected.GET("/members", s.organizationOnly(), s.listMembers)
	protected.POST("/invitations", s.organizationOnly(), s.requireRole("owner", "admin"), s.invite)
	protected.POST("/invitations/:token/accept", s.organizationOnly(), s.acceptInvite)
	protected.PATCH("/workspaces/current", s.requireRole("owner", "admin"), s.updateWorkspace)
	protected.GET("/billing", s.billing)
	protected.POST("/billing/checkout", s.requireRole("owner", "admin"), s.createCheckout)
	protected.POST("/billing/mock/:id/complete", s.requireRole("owner", "admin"), s.completeMockPayment)

	return r
}

func (s *Server) oauthProviders(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": s.authProviders.Names()})
}

func (s *Server) listPlans(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []gin.H{
		{"code": "free", "name": "免费版", "amountCents": 0, "currency": "CNY", "features": []string{"基础工作台", "单个 Workspace"}},
		{"code": "pro", "name": "专业版", "amountCents": 9900, "currency": "CNY", "features": []string{"完整成员管理", "更高使用额度", "优先支持"}},
	}})
}

func (s *Server) billing(c *gin.Context) {
	var accountID, planCode, status string
	err := s.db.QueryRow(c, `SELECT id,plan_code,status FROM billing_accounts WHERE workspace_id=$1`,
		c.GetString("workspace_id")).Scan(&accountID, &planCode, &status)
	if err != nil {
		fail(c, 404, "BILLING_ACCOUNT_NOT_FOUND", "Billing account not found")
		return
	}
	rows, err := s.db.Query(c, `SELECT id,provider,plan_code,amount_cents,currency,status,created_at
		FROM payment_transactions WHERE workspace_id=$1 ORDER BY created_at DESC LIMIT 20`,
		c.GetString("workspace_id"))
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "Could not load payments")
		return
	}
	defer rows.Close()
	transactions := []gin.H{}
	for rows.Next() {
		var id, provider, plan, currency, transactionStatus string
		var amount int
		var createdAt time.Time
		_ = rows.Scan(&id, &provider, &plan, &amount, &currency, &transactionStatus, &createdAt)
		transactions = append(transactions, gin.H{"id": id, "provider": provider, "planCode": plan,
			"amountCents": amount, "currency": currency, "status": transactionStatus, "createdAt": createdAt})
	}
	c.JSON(200, gin.H{"account": gin.H{"id": accountID, "planCode": planCode, "status": status},
		"provider": s.paymentProvider.Name(), "transactions": transactions})
}

func (s *Server) createCheckout(c *gin.Context) {
	var in struct {
		PlanCode  string `json:"planCode"`
		ReturnURL string `json:"returnUrl"`
	}
	if c.ShouldBindJSON(&in) != nil || in.PlanCode != "pro" {
		fail(c, 400, "INVALID_PLAN", "Only the pro plan is available for mock checkout")
		return
	}
	const amountCents = 9900
	var transactionID, accountID string
	err := s.db.QueryRow(c, `SELECT id FROM billing_accounts WHERE workspace_id=$1`,
		c.GetString("workspace_id")).Scan(&accountID)
	if err == nil {
		err = s.db.QueryRow(c, `INSERT INTO payment_transactions
			(workspace_id,billing_account_id,provider,plan_code,amount_cents,currency)
			VALUES($1,$2,$3,$4,$5,'CNY') RETURNING id`,
			c.GetString("workspace_id"), accountID, s.paymentProvider.Name(), in.PlanCode, amountCents).
			Scan(&transactionID)
	}
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "Could not create payment transaction")
		return
	}
	session, err := s.paymentProvider.CreateCheckout(c, payment.CheckoutRequest{
		TransactionID: transactionID, WorkspaceID: c.GetString("workspace_id"),
		PlanCode: in.PlanCode, AmountCents: amountCents, Currency: "CNY", ReturnURL: in.ReturnURL,
	})
	if err != nil {
		fail(c, 500, "PAYMENT_PROVIDER_ERROR", "Could not create checkout")
		return
	}
	_, _ = s.db.Exec(c, `UPDATE payment_transactions SET provider_reference=$1,updated_at=now() WHERE id=$2`,
		session.ProviderReference, transactionID)
	c.JSON(201, gin.H{"transactionId": transactionID, "session": session})
}

func (s *Server) completeMockPayment(c *gin.Context) {
	if s.paymentProvider.Name() != "mock" {
		fail(c, 404, "FEATURE_DISABLED", "Mock payments are disabled")
		return
	}
	tx, err := s.db.Begin(c)
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "Could not complete payment")
		return
	}
	defer tx.Rollback(c)
	var accountID, planCode string
	err = tx.QueryRow(c, `UPDATE payment_transactions SET status='succeeded',completed_at=now(),updated_at=now()
		WHERE id=$1 AND workspace_id=$2 AND status='pending' RETURNING billing_account_id,plan_code`,
		c.Param("id"), c.GetString("workspace_id")).Scan(&accountID, &planCode)
	if err != nil {
		fail(c, 409, "PAYMENT_NOT_PENDING", "Payment is not pending")
		return
	}
	if _, err = tx.Exec(c, `UPDATE billing_accounts SET plan_code=$1,status='active',updated_at=now() WHERE id=$2`,
		planCode, accountID); err != nil || tx.Commit(c) != nil {
		fail(c, 500, "INTERNAL_ERROR", "Could not activate plan")
		return
	}
	c.Status(204)
}

func (s *Server) EnsureMode(ctx context.Context) error {
	var stored string
	err := s.db.QueryRow(ctx, "SELECT value FROM system_settings WHERE key='saas_mode'").Scan(&stored)
	if errors.Is(err, pgx.ErrNoRows) {
		_, err = s.db.Exec(ctx, "INSERT INTO system_settings(key, value) VALUES ('saas_mode', $1)", s.cfg.Mode)
		return err
	}
	if err != nil {
		return err
	}
	if stored != s.cfg.Mode {
		return fmt.Errorf("configured SAAS_MODE %q does not match database mode %q; use switch-mode.ps1", s.cfg.Mode, stored)
	}
	return nil
}

func (s *Server) ready(c *gin.Context) {
	if err := s.db.Ping(c); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ready", "mode": s.cfg.Mode})
}

func (s *Server) register(c *gin.Context) {
	var in struct {
		Email, Password, DisplayName, WorkspaceName string
	}
	if err := c.ShouldBindJSON(&in); err != nil || !strings.Contains(in.Email, "@") || len(in.Password) < 10 {
		fail(c, http.StatusBadRequest, "VALIDATION_ERROR", "Valid email and a password of at least 10 characters are required")
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	name := strings.TrimSpace(in.DisplayName)
	if name == "" {
		name = strings.Split(email, "@")[0]
	}
	workspaceName := strings.TrimSpace(in.WorkspaceName)
	if s.cfg.Mode == "individual" || workspaceName == "" {
		workspaceName = name + "'s workspace"
	}
	passwordHash, err := hashPassword(in.Password)
	if err != nil {
		fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Could not create account")
		return
	}
	tx, err := s.db.Begin(c)
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "Could not create account")
		return
	}
	defer tx.Rollback(c)
	var userID, workspaceID string
	err = tx.QueryRow(c, `INSERT INTO users(email,password_hash,display_name) VALUES($1,$2,$3) RETURNING id`,
		email, passwordHash, name).Scan(&userID)
	if err != nil {
		fail(c, http.StatusConflict, "EMAIL_EXISTS", "An account with this email already exists")
		return
	}
	workspaceType := s.cfg.Mode
	if workspaceType == "individual" {
		workspaceType = "personal"
	}
	slug := strings.ToLower(strings.ReplaceAll(name, " ", "-")) + "-" + uuid.NewString()[:8]
	err = tx.QueryRow(c, `INSERT INTO workspaces(type,name,slug,owner_user_id) VALUES($1,$2,$3,$4) RETURNING id`,
		workspaceType, workspaceName, slug, userID).Scan(&workspaceID)
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "Could not create workspace")
		return
	}
	if _, err = tx.Exec(c, `INSERT INTO memberships(workspace_id,user_id,role) VALUES($1,$2,'owner')`,
		workspaceID, userID); err != nil {
		fail(c, 500, "INTERNAL_ERROR", "Could not initialize workspace membership")
		return
	}
	if _, err = tx.Exec(c, `INSERT INTO billing_accounts(workspace_id) VALUES($1)`, workspaceID); err != nil {
		fail(c, 500, "INTERNAL_ERROR", "Could not initialize workspace")
		return
	}
	if err = tx.Commit(c); err != nil {
		fail(c, 500, "INTERNAL_ERROR", "Could not create account")
		return
	}
	s.issueSession(c, userID, workspaceID, "owner")
}

func (s *Server) login(c *gin.Context) {
	var in struct{ Email, Password string }
	if c.ShouldBindJSON(&in) != nil {
		fail(c, 400, "VALIDATION_ERROR", "Email and password are required")
		return
	}
	var userID, passwordHash, workspaceID, role string
	err := s.db.QueryRow(c, `SELECT u.id,u.password_hash,m.workspace_id,m.role
		FROM users u JOIN memberships m ON m.user_id=u.id AND m.active
		WHERE u.email=lower($1) ORDER BY m.created_at LIMIT 1`, in.Email).
		Scan(&userID, &passwordHash, &workspaceID, &role)
	if err != nil || !verifyPassword(in.Password, passwordHash) {
		fail(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Email or password is incorrect")
		return
	}
	s.issueSession(c, userID, workspaceID, role)
}

func (s *Server) issueSession(c *gin.Context, userID, workspaceID, role string) {
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		UserID: userID, WorkspaceID: workspaceID, Role: role,
		RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(now.Add(s.cfg.AccessTokenTTL)), IssuedAt: jwt.NewNumericDate(now)},
	})
	access, err := token.SignedString([]byte(s.cfg.JWTSecret))
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "Could not create session")
		return
	}
	refresh := randomToken()
	_, err = s.db.Exec(c, `INSERT INTO refresh_tokens(user_id,token_hash,expires_at) VALUES($1,$2,$3)`,
		userID, tokenHash(refresh), now.Add(s.cfg.RefreshTokenTTL))
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "Could not create session")
		return
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("refresh_token", refresh, int(s.cfg.RefreshTokenTTL.Seconds()), "/api/v1/auth", "", s.cfg.CookieSecure, true)
	c.JSON(http.StatusOK, gin.H{"accessToken": access, "expiresIn": int(s.cfg.AccessTokenTTL.Seconds())})
}

func (s *Server) refresh(c *gin.Context) {
	raw, err := c.Cookie("refresh_token")
	if err != nil {
		fail(c, 401, "INVALID_SESSION", "Refresh token is missing")
		return
	}
	var userID, workspaceID, role string
	err = s.db.QueryRow(c, `UPDATE refresh_tokens SET revoked_at=now()
		WHERE token_hash=$1 AND revoked_at IS NULL AND expires_at>now()
		RETURNING user_id`, tokenHash(raw)).Scan(&userID)
	if err == nil {
		err = s.db.QueryRow(c, `SELECT workspace_id,role FROM memberships
			WHERE user_id=$1 AND active ORDER BY created_at LIMIT 1`, userID).Scan(&workspaceID, &role)
	}
	if err != nil {
		fail(c, 401, "INVALID_SESSION", "Refresh token is invalid or expired")
		return
	}
	s.issueSession(c, userID, workspaceID, role)
}

func (s *Server) logout(c *gin.Context) {
	if raw, err := c.Cookie("refresh_token"); err == nil {
		_, _ = s.db.Exec(c, "UPDATE refresh_tokens SET revoked_at=now() WHERE token_hash=$1", tokenHash(raw))
	}
	c.SetCookie("refresh_token", "", -1, "/api/v1/auth", "", s.cfg.CookieSecure, true)
	c.Status(http.StatusNoContent)
}

func (s *Server) authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			fail(c, 401, "UNAUTHENTICATED", "Authentication is required")
			c.Abort()
			return
		}
		var cl claims
		token, err := jwt.ParseWithClaims(strings.TrimPrefix(header, "Bearer "), &cl,
			func(token *jwt.Token) (any, error) {
				if token.Method != jwt.SigningMethodHS256 {
					return nil, errors.New("unexpected signing method")
				}
				return []byte(s.cfg.JWTSecret), nil
			})
		if err != nil || !token.Valid {
			fail(c, 401, "INVALID_TOKEN", "Access token is invalid or expired")
			c.Abort()
			return
		}
		var active bool
		err = s.db.QueryRow(c, `SELECT active FROM memberships WHERE user_id=$1 AND workspace_id=$2`, cl.UserID, cl.WorkspaceID).Scan(&active)
		if err != nil || !active {
			fail(c, 403, "WORKSPACE_ACCESS_DENIED", "Workspace access is no longer active")
			c.Abort()
			return
		}
		c.Set("user_id", cl.UserID)
		c.Set("workspace_id", cl.WorkspaceID)
		c.Set("role", cl.Role)
		c.Next()
	}
}

func (s *Server) organizationOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		if s.cfg.Mode != "organization" {
			fail(c, 404, "FEATURE_DISABLED", "Organization features are disabled")
			c.Abort()
			return
		}
		c.Next()
	}
}

func (s *Server) requireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		current := c.GetString("role")
		for _, role := range roles {
			if current == role {
				c.Next()
				return
			}
		}
		fail(c, 403, "FORBIDDEN", "You do not have permission for this action")
		c.Abort()
	}
}

func (s *Server) me(c *gin.Context) {
	var email, name string
	var avatar *string
	if err := s.db.QueryRow(c, "SELECT email,display_name,avatar_url FROM users WHERE id=$1", c.GetString("user_id")).Scan(&email, &name, &avatar); err != nil {
		fail(c, 404, "NOT_FOUND", "User not found")
		return
	}
	c.JSON(200, gin.H{"id": c.GetString("user_id"), "email": email, "displayName": name, "avatarUrl": avatar})
}

func (s *Server) updateMe(c *gin.Context) {
	var in struct{ DisplayName string }
	if c.ShouldBindJSON(&in) != nil || strings.TrimSpace(in.DisplayName) == "" {
		fail(c, 400, "VALIDATION_ERROR", "Display name is required")
		return
	}
	_, err := s.db.Exec(c, "UPDATE users SET display_name=$1,updated_at=now() WHERE id=$2", strings.TrimSpace(in.DisplayName), c.GetString("user_id"))
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "Could not update profile")
		return
	}
	c.Status(204)
}

func (s *Server) listWorkspaces(c *gin.Context) {
	rows, err := s.db.Query(c, `SELECT w.id,w.name,w.slug,w.type,m.role FROM workspaces w
		JOIN memberships m ON m.workspace_id=w.id WHERE m.user_id=$1 AND m.active ORDER BY w.created_at`, c.GetString("user_id"))
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "Could not list workspaces")
		return
	}
	defer rows.Close()
	items := []gin.H{}
	for rows.Next() {
		var id, name, slug, kind, role string
		_ = rows.Scan(&id, &name, &slug, &kind, &role)
		items = append(items, gin.H{"id": id, "name": name, "slug": slug, "type": kind, "role": role})
	}
	c.JSON(200, gin.H{"items": items})
}

func (s *Server) selectWorkspace(c *gin.Context) {
	if s.cfg.Mode != "organization" {
		fail(c, 404, "FEATURE_DISABLED", "Workspace switching is disabled")
		return
	}
	var role string
	err := s.db.QueryRow(c, `SELECT role FROM memberships
		WHERE workspace_id=$1 AND user_id=$2 AND active`, c.Param("id"), c.GetString("user_id")).Scan(&role)
	if err != nil {
		fail(c, 403, "WORKSPACE_ACCESS_DENIED", "You do not have access to this workspace")
		return
	}
	s.issueSession(c, c.GetString("user_id"), c.Param("id"), role)
}

func (s *Server) dashboard(c *gin.Context) {
	var name, plan string
	var members int
	err := s.db.QueryRow(c, `SELECT w.name,b.plan_code,(SELECT count(*) FROM memberships m WHERE m.workspace_id=w.id AND m.active)
		FROM workspaces w JOIN billing_accounts b ON b.workspace_id=w.id WHERE w.id=$1`, c.GetString("workspace_id")).
		Scan(&name, &plan, &members)
	if err != nil {
		fail(c, 404, "NOT_FOUND", "Workspace not found")
		return
	}
	c.JSON(200, gin.H{"workspaceName": name, "plan": plan, "memberCount": members, "mode": s.cfg.Mode})
}

func (s *Server) listMembers(c *gin.Context) {
	rows, err := s.db.Query(c, `SELECT u.id,u.email,u.display_name,m.role,m.active FROM memberships m
		JOIN users u ON u.id=m.user_id WHERE m.workspace_id=$1 ORDER BY m.created_at`, c.GetString("workspace_id"))
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "Could not list members")
		return
	}
	defer rows.Close()
	items := []gin.H{}
	for rows.Next() {
		var id, email, name, role string
		var active bool
		_ = rows.Scan(&id, &email, &name, &role, &active)
		items = append(items, gin.H{"id": id, "email": email, "displayName": name, "role": role, "active": active})
	}
	c.JSON(200, gin.H{"items": items})
}

func (s *Server) invite(c *gin.Context) {
	var in struct{ Email, Role string }
	if c.ShouldBindJSON(&in) != nil || !strings.Contains(in.Email, "@") {
		fail(c, 400, "VALIDATION_ERROR", "Valid email is required")
		return
	}
	if in.Role != "admin" && in.Role != "member" {
		in.Role = "member"
	}
	raw := randomToken()
	_, err := s.db.Exec(c, `INSERT INTO invitations(workspace_id,email,role,token_hash,invited_by,expires_at)
		VALUES($1,lower($2),$3,$4,$5,now()+interval '7 days')`,
		c.GetString("workspace_id"), in.Email, in.Role, tokenHash(raw), c.GetString("user_id"))
	if err != nil {
		fail(c, 409, "INVITATION_EXISTS", "Could not create invitation")
		return
	}
	s.enqueueEmail(c, strings.ToLower(in.Email), "workspace_invitation",
		s.cfg.AppURL+"/invite/"+raw)
	c.JSON(201, gin.H{"token": raw, "expiresIn": 604800})
}

func (s *Server) acceptInvite(c *gin.Context) {
	var workspaceID, email, role string
	err := s.db.QueryRow(c, `SELECT workspace_id,email,role FROM invitations
		WHERE token_hash=$1 AND accepted_at IS NULL AND disabled_at IS NULL AND expires_at>now()`,
		tokenHash(c.Param("token"))).Scan(&workspaceID, &email, &role)
	if err != nil {
		fail(c, 410, "INVITATION_INVALID", "Invitation is invalid or expired")
		return
	}
	var currentEmail string
	_ = s.db.QueryRow(c, "SELECT email FROM users WHERE id=$1", c.GetString("user_id")).Scan(&currentEmail)
	if currentEmail != email {
		fail(c, 403, "INVITATION_EMAIL_MISMATCH", "Sign in with the invited email address")
		return
	}
	tx, err := s.db.Begin(c)
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "Could not accept invitation")
		return
	}
	defer tx.Rollback(c)
	tag, err := tx.Exec(c, `UPDATE invitations SET accepted_at=now()
		WHERE token_hash=$1 AND accepted_at IS NULL`, tokenHash(c.Param("token")))
	if err != nil || tag.RowsAffected() != 1 {
		fail(c, 409, "INVITATION_ALREADY_USED", "Invitation was already accepted")
		return
	}
	_, err = tx.Exec(c, `INSERT INTO memberships(workspace_id,user_id,role) VALUES($1,$2,$3)
		ON CONFLICT(workspace_id,user_id) DO UPDATE SET role=excluded.role,active=true,updated_at=now()`,
		workspaceID, c.GetString("user_id"), role)
	if err != nil || tx.Commit(c) != nil {
		fail(c, 500, "INTERNAL_ERROR", "Could not accept invitation")
		return
	}
	c.Status(204)
}

func (s *Server) updateWorkspace(c *gin.Context) {
	var in struct{ Name string }
	if c.ShouldBindJSON(&in) != nil || strings.TrimSpace(in.Name) == "" {
		fail(c, 400, "VALIDATION_ERROR", "Workspace name is required")
		return
	}
	_, err := s.db.Exec(c, "UPDATE workspaces SET name=$1,updated_at=now() WHERE id=$2", strings.TrimSpace(in.Name), c.GetString("workspace_id"))
	if err != nil {
		fail(c, 500, "INTERNAL_ERROR", "Could not update workspace")
		return
	}
	c.Status(204)
}

func (s *Server) forgotPassword(c *gin.Context) {
	var in struct{ Email string }
	if c.ShouldBindJSON(&in) != nil {
		fail(c, 400, "VALIDATION_ERROR", "Email is required")
		return
	}
	var userID string
	if s.db.QueryRow(c, "SELECT id FROM users WHERE email=lower($1)", in.Email).Scan(&userID) == nil {
		raw := randomToken()
		_, _ = s.db.Exec(c, `INSERT INTO password_reset_tokens(user_id,token_hash,expires_at)
			VALUES($1,$2,now()+interval '1 hour')`, userID, tokenHash(raw))
		s.enqueueEmail(c, strings.ToLower(in.Email), "password_reset",
			s.cfg.AppURL+"/reset-password/"+raw)
		// Development response. Production worker should send this token by email.
		if gin.Mode() != gin.ReleaseMode {
			c.JSON(202, gin.H{"message": "If the account exists, a reset email will be sent", "developmentToken": raw})
			return
		}
	}
	c.JSON(202, gin.H{"message": "If the account exists, a reset email will be sent"})
}

func (s *Server) enqueueEmail(ctx context.Context, email, kind, url string) {
	payload, err := json.Marshal(map[string]string{"email": email, "kind": kind, "url": url})
	if err != nil {
		return
	}
	_ = s.rdb.LPush(ctx, "jobs:email", payload).Err()
}

func (s *Server) resetPassword(c *gin.Context) {
	var in struct{ Token, Password string }
	if c.ShouldBindJSON(&in) != nil || len(in.Password) < 10 {
		fail(c, 400, "VALIDATION_ERROR", "Token and a password of at least 10 characters are required")
		return
	}
	hash, _ := hashPassword(in.Password)
	tx, _ := s.db.Begin(c)
	if tx == nil {
		fail(c, 500, "INTERNAL_ERROR", "Could not reset password")
		return
	}
	defer tx.Rollback(c)
	var userID string
	err := tx.QueryRow(c, `UPDATE password_reset_tokens SET used_at=now()
		WHERE token_hash=$1 AND used_at IS NULL AND expires_at>now() RETURNING user_id`, tokenHash(in.Token)).Scan(&userID)
	if err != nil {
		fail(c, 410, "RESET_TOKEN_INVALID", "Reset token is invalid or expired")
		return
	}
	_, err = tx.Exec(c, `UPDATE users SET password_hash=$1,updated_at=now() WHERE id=$2`, hash, userID)
	if err == nil {
		_, err = tx.Exec(c, `UPDATE refresh_tokens SET revoked_at=now() WHERE user_id=$1 AND revoked_at IS NULL`, userID)
	}
	if err != nil || tx.Commit(c) != nil {
		fail(c, 500, "INTERNAL_ERROR", "Could not reset password")
		return
	}
	c.Status(204)
}

func requestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-ID")
		if id == "" {
			id = uuid.NewString()
		}
		c.Header("X-Request-ID", id)
		c.Next()
	}
}

func cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-ID")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func fail(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message}, "requestId": c.Writer.Header().Get("X-Request-ID")})
}

func randomToken() string {
	data := make([]byte, 32)
	_, _ = rand.Read(data)
	return base64.RawURLEncoding.EncodeToString(data)
}

func tokenHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(password), salt, 1, 64*1024, 4, 32)
	return fmt.Sprintf("$argon2id$v=19$m=65536,t=1,p=4$%s$%s",
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(hash)), nil
}

func verifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[4])
	expected, err2 := base64.RawStdEncoding.DecodeString(parts[5])
	if err1 != nil || err2 != nil {
		return false
	}
	actual := argon2.IDKey([]byte(password), salt, 1, 64*1024, 4, 32)
	return string(actual) == string(expected)
}
