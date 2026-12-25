package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"hercules/backend/internal/academy"
	"hercules/backend/internal/article"
	"hercules/backend/internal/athlete"
	"hercules/backend/internal/auth"
	"hercules/backend/internal/availability"
	"hercules/backend/internal/billing"
	"hercules/backend/internal/club"
	"hercules/backend/internal/db"
	"hercules/backend/internal/form"
	"hercules/backend/internal/shared/authctx"
	"hercules/backend/internal/shared/config"
	"hercules/backend/internal/shared/mailer"
	"hercules/backend/internal/shared/middleware"
	"hercules/backend/internal/shared/observability"
	"hercules/backend/internal/shared/response"
	"hercules/backend/internal/shared/storage"
	"hercules/backend/internal/tenant"
)

func main() {
	cfg := config.Load()
	logger := observability.InitLogger(cfg.AppEnv, cfg.LogFormat, cfg.LogLevel)
	metricsReg := observability.NewRegistry("hercules-backend", cfg.AppEnv)

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
		if len(cfg.JWTSecret) < 32 {
			slog.Error("invalid_config", slog.String("reason", "JWT_SECRET ha de tenir mínim 32 caràcters en producció"))
			os.Exit(1)
		}
		if _, err := billing.ParseMasterKey(cfg.CertEncryptionKey); err != nil {
			slog.Error("invalid_config", slog.String("reason", "CERT_ENCRYPTION_KEY invàlida en producció"), slog.Any("error", err))
			os.Exit(1)
		}
	}

	if cfg.AutoMigrate {
		slog.Info("running_migrations")
		if err := db.RunMigrations(cfg.DatabaseURL); err != nil {
			slog.Error("migration_failed", slog.Any("error", err))
			os.Exit(1)
		}
		slog.Info("migrations_completed")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database_connect_failed", slog.Any("error", err))
		os.Exit(1)
	}
	defer pool.Close()
	metricsReg.SetDBPoolProvider(func() observability.DBPoolSnapshot {
		st := pool.Stat()
		if st == nil {
			return observability.DBPoolSnapshot{}
		}
		return observability.DBPoolSnapshot{
			AcquiredConns:        st.AcquiredConns(),
			IdleConns:            st.IdleConns(),
			TotalConns:           st.TotalConns(),
			MaxConns:             st.MaxConns(),
			AcquireCount:         st.AcquireCount(),
			EmptyAcquireCount:    st.EmptyAcquireCount(),
			CanceledAcquireCount: st.CanceledAcquireCount(),
		}
	})

	storageSvc, err := storage.NewService(ctx, storage.R2Config{
		AccountID:       cfg.R2AccountID,
		AccessKeyID:     cfg.R2AccessKeyID,
		SecretAccessKey: cfg.R2SecretAccessKey,
		Bucket:          cfg.R2Bucket,
		PublicURL:       cfg.R2PublicURL,
		LocalDir:        cfg.UploadsDir,
		RequireR2:       cfg.AppEnv == "production",
	})
	if err != nil {
		slog.Error("storage_init_failed", slog.Any("error", err))
		os.Exit(1)
	}

	if cfg.DisableMail {
		slog.Info("mailing_disabled_for_env")
	}

	mailSvc := mailer.NewSMTPMailer(mailer.SMTPConfig{
		Host:        cfg.SMTPHost,
		Port:        cfg.SMTPPort,
		User:        cfg.SMTPUser,
		Pass:        cfg.SMTPPass,
		From:        cfg.SMTPFrom,
		DisableMail: cfg.DisableMail,
	})

	tenantRepo := tenant.NewPostgresRepository(pool)
	tenantSvc := tenant.NewService(tenantRepo, storageSvc, mailSvc, cfg.FrontendURL)
	tenantSvc.SetEncryptionKey(cfg.CertEncryptionKey)
	storageSvc.SetQuotaTracker(tenantRepo)
	mailSvc.SetTenantSMTPResolver(tenantSvc.GetTenantSMTPConfig)
	tenantHandler := tenant.NewHandler(tenantSvc)

	authRepo := auth.NewPostgresRepository(pool)
	authSvc := auth.NewService(authRepo, tenantSvc, mailSvc, cfg.JWTSecret, cfg.FrontendURL)
	authHandler := auth.NewHandler(authSvc, cfg.AppEnv == "production")

	articleRepo := article.NewPostgresRepository(pool)
	articleSvc := article.NewService(articleRepo)
	articleHandler := article.NewHandler(articleSvc)

	athleteRepo := athlete.NewPostgresRepository(pool)
	athleteSvc := athlete.NewService(athleteRepo, tenantSvc, mailSvc, cfg.FrontendURL)
	athleteSvc.SetQuotaValidator(articleSvc)
	athleteHandler := athlete.NewHandler(athleteSvc)
	authSvc.SetAthleteOwnershipChecker(athleteSvc)

	billingRepo := billing.NewPostgresRepository(pool)
	billingSvc := billing.NewService(billingRepo, tenantSvc, athleteSvc, articleSvc, cfg.CertEncryptionKey)
	billingHandler := billing.NewHandler(billingSvc)

	availabilityRepo := availability.NewPostgresRepository(pool)
	availabilitySvc := availability.NewService(availabilityRepo, athleteSvc, mailSvc, cfg.FrontendURL)
	availabilityHandler := availability.NewHandler(availabilitySvc)
	availabilitySvc.StartCron(ctx)

	formRepo := form.NewPostgresRepository(pool)
	formSvc := form.NewService(formRepo, tenantSvc, athleteSvc, storageSvc, mailSvc, cfg.FrontendURL)
	formHandler := form.NewHandler(formSvc)

	academyRepo := academy.NewPostgresRepository(pool)
	academySvc := academy.NewService(academyRepo, tenantSvc, athleteSvc, storageSvc)
	academyHandler := academy.NewHandler(academySvc)

	clubRepo := club.NewPostgresRepository(pool)
	clubSvc := club.NewService(clubRepo, storageSvc)
	clubHandler := club.NewHandler(clubSvc)

	if err := authSvc.EnsureBootstrapPlatformAdmin(ctx, cfg.BootstrapAdminEmail, cfg.BootstrapAdminPassword); err != nil {
		slog.Error("bootstrap_admin_failed", slog.Any("error", err))
		os.Exit(1)
	}
	if cfg.DummyData {
		if err := db.SeedSandboxTenant(ctx, pool); err != nil {
			slog.Error("sandbox_seed_failed", slog.Any("error", err))
			os.Exit(1)
		}
	}

	router := gin.New()
	if err := router.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		slog.Error("trusted_proxies_config_failed", slog.Any("error", err))
		os.Exit(1)
	}
	router.Use(
		middleware.RequestID(),
		metricsReg.GinMiddleware(logger),
		observability.GinRecovery(logger),
		middleware.SecurityHeaders(cfg.AppEnv == "production"),
		middleware.CORS(cfg.AllowedOrigins),
	)

	healthHandler := func(c *gin.Context) {
		pingCtx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		dbStatus := "connected"
		status := http.StatusOK
		if err := pool.Ping(pingCtx); err != nil {
			dbStatus = "disconnected"
			status = http.StatusServiceUnavailable
		}

		response.JSON(c, status, gin.H{
			"status":         map[bool]string{true: "ok", false: "degraded"}[status == http.StatusOK],
			"env":            cfg.AppEnv,
			"database":       dbStatus,
			"uptime_seconds": metricsReg.UptimeSeconds(),
		})
	}

	router.GET("/health", healthHandler)
	router.GET("/api/health", healthHandler)

	// Endpoint de mètriques (Prometheus 0.0.4 per defecte o JSON amb ?format=json / Accept: application/json)
	metricsHandler := metricsReg.Handler(cfg.MetricsToken)
	router.GET("/metrics", metricsHandler)
	router.GET("/api/metrics", metricsHandler)

	// Servei local de fallback només en desenvolupament quan no hi ha R2 configurat.
	if cfg.AppEnv != "production" && !storageSvc.UseR2() {
		router.Static("/api/uploads", cfg.UploadsDir)
	}

	api := router.Group("/api")

	loginRateLimit := middleware.RateLimit(30, time.Minute)
	refreshRateLimit := middleware.RateLimit(60, time.Minute)
	forgotRateLimit := middleware.RateLimit(15, time.Minute)
	tokenRateLimit := middleware.RateLimit(15, time.Minute)
	publicFormRateLimit := middleware.RateLimit(30, time.Minute)

	// Rutes públiques
	api.GET("/public/tenants/:nom_web/branding", tenantHandler.GetPublicBranding)
	api.GET("/public/tenants/:nom_web/forms/:slug", formHandler.GetPublicForm)
	api.POST("/public/tenants/:nom_web/forms/:slug/responses", publicFormRateLimit, authctx.OptionalAuth(cfg.JWTSecret, authSvc.CheckUserStatus), formHandler.SubmitPublicFormResponse)
	api.GET("/public/tenants/:nom_web/forms/:slug/share", formHandler.GetPublicFormShareHTML)
	api.POST("/auth/login", loginRateLimit, authHandler.Login)
	api.POST("/auth/refresh", refreshRateLimit, authHandler.Refresh)
	api.POST("/auth/logout", authHandler.Logout)
	api.POST("/auth/forgot-password", forgotRateLimit, authHandler.ForgotPassword)
	api.POST("/auth/reset-password", tokenRateLimit, authHandler.ResetPassword)
	api.POST("/auth/verify-email-change", tokenRateLimit, authHandler.VerifyEmailChange)

	// Rutes autenticades permeses fins i tot amb must_change_password = true
	authRequired := api.Group("")
	authRequired.Use(authctx.RequireAuth(cfg.JWTSecret, authSvc.CheckUserStatus))
	{
		authRequired.GET("/auth/me", authHandler.GetMe)
		authRequired.POST("/auth/change-password", authHandler.ChangePassword)
	}

	// Rutes autenticades bloquejades si must_change_password = true
	ready := api.Group("")
	ready.Use(authctx.RequireAuth(cfg.JWTSecret, authSvc.CheckUserStatus), authctx.BlockIfMustChangePassword())
	{
		ready.PUT("/auth/me", authHandler.UpdateMe)
		ready.POST("/auth/me/email-change", authHandler.RequestEmailChange)
		ready.POST("/auth/assisted-password-reset", authctx.RequireCoach(), authHandler.AssistedPasswordReset)

		// Gestió global de tenants (platform_admin)
		platform := ready.Group("/platform")
		platform.Use(authctx.RequirePlatformAdmin())
		{
			platform.GET("/tenants", tenantHandler.ListPlatformTenants)
			platform.POST("/tenants", tenantHandler.CreatePlatformTenant)
			platform.GET("/tenants/:tenant_id", tenantHandler.GetPlatformTenant)
			platform.PATCH("/tenants/:tenant_id", tenantHandler.UpdatePlatformTenantBasic)
			platform.PATCH("/tenants/:tenant_id/status", tenantHandler.UpdatePlatformTenantStatus)
		}

		// Branding del propi tenant (lectura: qualsevol membre del tenant; escriptura: coach admin)
		tenantGroup := ready.Group("/tenant")
		tenantGroup.Use(authctx.RequireTenantUser())
		{
			tenantGroup.GET("/branding", tenantHandler.GetMyBranding)

			tenantAdmin := tenantGroup.Group("")
			tenantAdmin.Use(authctx.RequireTenantAdmin())
			{
				tenantAdmin.PUT("/branding", tenantHandler.UpdateMyBranding)
				tenantAdmin.POST("/branding/logo", tenantHandler.UploadMyLogo)
				tenantAdmin.GET("/coaches", tenantHandler.ListCoaches)
				tenantAdmin.POST("/coaches", tenantHandler.CreateCoach)
				tenantAdmin.PATCH("/coaches/:coach_id", tenantHandler.UpdateCoach)
				tenantAdmin.PATCH("/coaches/:coach_id/status", tenantHandler.UpdateCoachStatus)
			}
		}

		// Perfil fiscal propi de l'atleta (US-ATH-07)
		athleteSelf := ready.Group("/athletes/me")
		athleteSelf.Use(authctx.RequireAthlete())
		{
			athleteSelf.GET("/billing-profile", athleteHandler.GetMyBillingProfile)
			athleteSelf.PUT("/billing-profile", athleteHandler.UpdateMyBillingProfile)
		}

		// Disponibilitat (Èpica 3)
		av := ready.Group("/availability")
		av.Use(authctx.RequireTenantUser())
		{
			// Catàleg d'activitats: lectura coach/athlete; escriptura admin del club
			av.GET("/activities", availabilityHandler.ListActivities)
			avAdmin := av.Group("")
			avAdmin.Use(authctx.RequireTenantAdmin())
			{
				avAdmin.POST("/activities", availabilityHandler.CreateActivity)
				avAdmin.PUT("/activities/order", availabilityHandler.ReorderActivities)
				avAdmin.PATCH("/activities/:activity_id", availabilityHandler.UpdateActivity)
				avAdmin.POST("/activities/:activity_id/deactivate", availabilityHandler.DeactivateActivity)
				avAdmin.POST("/activities/:activity_id/reactivate", availabilityHandler.ReactivateActivity)
				avAdmin.PUT("/cron-config", availabilityHandler.UpdateCronConfig)
			}

			avCoach := av.Group("")
			avCoach.Use(authctx.RequireCoach())
			{
				avCoach.GET("/cron-config", availabilityHandler.GetCronConfig)
				avCoach.GET("/weeks", availabilityHandler.ListWeeks)
				avCoach.POST("/weeks", availabilityHandler.OpenWeek)
				avCoach.PATCH("/weeks/:week_id", availabilityHandler.UpdateWeekStatus)
				avCoach.GET("/weeks/:week_id/matrix", availabilityHandler.GetWeekMatrix)
				avCoach.GET("/weeks/:week_id/athletes/:athlete_id", availabilityHandler.GetAthleteWeekDetail)
				avCoach.PUT("/weeks/:week_id/athletes/:athlete_id/managed", availabilityHandler.SetAthleteWeekManaged)
				avCoach.PUT("/weeks/:week_id/athletes/:athlete_id/absent", availabilityHandler.SetAthleteWeekAbsent)
				avCoach.POST("/weeks/:week_id/athletes/:athlete_id/reminder", availabilityHandler.SendAthleteReminder)
			}

			avAthlete := av.Group("/me")
			avAthlete.Use(authctx.RequireAthlete())
			{
				avAthlete.GET("/weeks", availabilityHandler.ListMyWeeks)
				avAthlete.GET("/weeks/:week_id", availabilityHandler.GetMyWeek)
				avAthlete.PUT("/weeks/:week_id", availabilityHandler.SaveMyWeek)
				avAthlete.POST("/weeks/:week_id/copy-day", availabilityHandler.CopyMyDay)
				avAthlete.PUT("/weeks/:week_id/status", availabilityHandler.SetMyWeekStatus)
				avAthlete.POST("/weeks/:week_id/apply-template", availabilityHandler.ApplyMyTemplate)
				avAthlete.GET("/templates", availabilityHandler.ListMyTemplates)
				avAthlete.POST("/templates", availabilityHandler.CreateMyTemplate)
				avAthlete.DELETE("/templates/:template_id", availabilityHandler.DeleteMyTemplate)
			}
		}

		// Articles i quotes (Èpica 4 — exclusiu Admin del club)
		articlesGroup := ready.Group("/articles")
		articlesGroup.Use(authctx.RequireTenantAdmin())
		{
			articlesGroup.GET("", articleHandler.ListArticles)
			articlesGroup.POST("", articleHandler.CreateArticle)
			articlesGroup.GET("/:article_id", articleHandler.GetArticle)
			articlesGroup.PUT("/:article_id", articleHandler.UpdateArticle)
			articlesGroup.PATCH("/:article_id/status", articleHandler.UpdateArticleStatus)
		}

		// Facturació i certificats digitals (Èpica 4)
		billingGroup := ready.Group("/billing")
		{
			// Portal propi de l'atleta (US-BIL-10)
			myInvoices := billingGroup.Group("/my-invoices")
			myInvoices.Use(authctx.RequireAthlete())
			{
				myInvoices.GET("", billingHandler.ListMyInvoices)
				myInvoices.GET("/:invoice_id", billingHandler.GetMyInvoice)
			}

			// Administració del club (exclusiu coach amb is_tenant_admin = true)
			billingAdmin := billingGroup.Group("")
			billingAdmin.Use(authctx.RequireTenantAdmin())
			{
				billingAdmin.GET("/config", billingHandler.GetConfig)
				billingAdmin.PUT("/config", billingHandler.UpdateConfig)

				billingAdmin.GET("/taxes", billingHandler.ListTaxes)
				billingAdmin.POST("/taxes", billingHandler.CreateTax)
				billingAdmin.PUT("/taxes/:tax_id", billingHandler.UpdateTax)
				billingAdmin.PATCH("/taxes/:tax_id/status", billingHandler.UpdateTaxStatus)

				billingAdmin.GET("/series", billingHandler.ListSeries)
				billingAdmin.POST("/series", billingHandler.CreateSeries)
				billingAdmin.PUT("/series/:series_id", billingHandler.UpdateSeries)
				billingAdmin.PATCH("/series/:series_id/status", billingHandler.UpdateSeriesStatus)

				billingAdmin.GET("/clients", billingHandler.ListClients)
				billingAdmin.POST("/clients", billingHandler.CreateClient)
				billingAdmin.GET("/clients/:client_id", billingHandler.GetClient)
				billingAdmin.PUT("/clients/:client_id", billingHandler.UpdateClient)
				billingAdmin.PATCH("/clients/:client_id/status", billingHandler.UpdateClientStatus)

				billingAdmin.GET("/monthly-grid", billingHandler.GetMonthlyGrid)
				billingAdmin.POST("/monthly-grid/generate", billingHandler.GenerateMonthlyInvoices)

				billingAdmin.GET("/invoices", billingHandler.ListInvoices)
				billingAdmin.POST("/invoices", billingHandler.CreateInvoice)
				billingAdmin.GET("/invoices/:invoice_id", billingHandler.GetInvoice)
				billingAdmin.PUT("/invoices/:invoice_id", billingHandler.UpdateInvoice)
				billingAdmin.DELETE("/invoices/:invoice_id", billingHandler.DeleteDraftInvoice)
				billingAdmin.POST("/invoices/:invoice_id/issue", billingHandler.IssueInvoice)
				billingAdmin.PATCH("/invoices/:invoice_id/payment", billingHandler.UpdateInvoicePayment)
				billingAdmin.POST("/invoices/:invoice_id/rectify", billingHandler.RectifyInvoice)

				billingAdmin.GET("/certificates", billingHandler.ListCertificates)
				billingAdmin.POST("/certificates", billingHandler.UploadCertificate)
				billingAdmin.POST("/certificates/:certificate_id/deactivate", billingHandler.DeactivateCertificate)
			}
		}

		// Formularis i respostes (Èpica 5 — tots els entrenadors del tenant)
		formsGroup := ready.Group("/forms")
		formsGroup.Use(authctx.RequireCoach())
		{
			formsGroup.GET("/coaches", formHandler.ListAssignableCoaches)
			formsGroup.GET("", formHandler.ListForms)
			formsGroup.POST("", formHandler.CreateForm)
			formsGroup.GET("/:form_id", formHandler.GetForm)
			formsGroup.PUT("/:form_id", formHandler.UpdateForm)
			formsGroup.DELETE("/:form_id", formHandler.DeleteForm)
			formsGroup.PATCH("/:form_id/status", formHandler.UpdateFormStatus)
			formsGroup.POST("/:form_id/cover", formHandler.UploadFormCover)
			formsGroup.DELETE("/:form_id/cover", formHandler.DeleteFormCover)
			formsGroup.POST("/:form_id/clone", formHandler.CloneForm)

			formsGroup.GET("/:form_id/responses", formHandler.ListResponses)
			formsGroup.GET("/:form_id/responses/export", formHandler.ExportResponsesCSV)
			formsGroup.GET("/:form_id/responses/:response_id", formHandler.GetResponse)
			formsGroup.PATCH("/:form_id/responses/:response_id", formHandler.UpdateResponse)
			formsGroup.POST("/:form_id/responses/:response_id/create-athlete", formHandler.CreateAthleteFromResponse)
		}

		// Acadèmia (Èpica 6)
		academyGroup := ready.Group("/academy")
		academyGroup.Use(authctx.RequireTenantUser())
		{
			academyGroup.GET("/categories", academyHandler.ListCategories)
			academyGroup.GET("/tags", academyHandler.ListTags)

			academyAdmin := academyGroup.Group("")
			academyAdmin.Use(authctx.RequireTenantAdmin())
			{
				academyAdmin.GET("/coaches", academyHandler.ListFilterCoaches)
			}

			academyCoach := academyGroup.Group("")
			academyCoach.Use(authctx.RequireCoach())
			{
				academyCoach.POST("/categories", academyHandler.CreateCategory)
				academyCoach.PATCH("/categories/reorder", academyHandler.ReorderCategories)
				academyCoach.PUT("/categories/:category_id", academyHandler.UpdateCategory)
				academyCoach.DELETE("/categories/:category_id", academyHandler.DeleteCategory)

				academyCoach.GET("/lessons", academyHandler.ListManageLessons)
				academyCoach.POST("/lessons", academyHandler.CreateLesson)
				academyCoach.PATCH("/lessons/reorder", academyHandler.ReorderLessons)
				academyCoach.GET("/lessons/:lesson_id", academyHandler.GetManageLesson)
				academyCoach.PUT("/lessons/:lesson_id", academyHandler.UpdateLesson)
				academyCoach.DELETE("/lessons/:lesson_id", academyHandler.DeleteLesson)
				academyCoach.PATCH("/lessons/:lesson_id/publish", academyHandler.UpdateLessonPublishStatus)

				academyCoach.POST("/lessons/:lesson_id/cover", academyHandler.UploadLessonCover)
				academyCoach.DELETE("/lessons/:lesson_id/cover", academyHandler.DeleteLessonCover)

				academyCoach.POST("/lessons/:lesson_id/images", academyHandler.UploadLessonImage)
				academyCoach.PATCH("/lessons/:lesson_id/images/reorder", academyHandler.ReorderLessonImages)
				academyCoach.PATCH("/lessons/:lesson_id/images/:image_id", academyHandler.UpdateLessonImage)
				academyCoach.DELETE("/lessons/:lesson_id/images/:image_id", academyHandler.DeleteLessonImage)

				academyCoach.POST("/lessons/:lesson_id/documents", academyHandler.UploadLessonDocument)
				academyCoach.PATCH("/lessons/:lesson_id/documents/reorder", academyHandler.ReorderLessonDocuments)
				academyCoach.DELETE("/lessons/:lesson_id/documents/:document_id", academyHandler.DeleteLessonDocument)

				academyCoach.POST("/lessons/:lesson_id/videos/external", academyHandler.AddExternalLessonVideo)
				academyCoach.POST("/lessons/:lesson_id/videos/presign", academyHandler.PresignLessonVideoUpload)
				academyCoach.PUT("/lessons/:lesson_id/videos/local-upload/:upload_token", academyHandler.UploadLocalLessonVideo)
				academyCoach.POST("/lessons/:lesson_id/videos/confirm", academyHandler.ConfirmLessonVideoUpload)
				academyCoach.PATCH("/lessons/:lesson_id/videos/reorder", academyHandler.ReorderLessonVideos)
				academyCoach.PATCH("/lessons/:lesson_id/videos/:video_id", academyHandler.UpdateLessonVideo)
				academyCoach.DELETE("/lessons/:lesson_id/videos/:video_id", academyHandler.DeleteLessonVideo)

				academyCoach.GET("/lessons/:lesson_id/progress", academyHandler.GetLessonProgressSummary)
			}

			academyAthlete := academyGroup.Group("/catalog")
			academyAthlete.Use(authctx.RequireAthlete())
			{
				academyAthlete.GET("", academyHandler.ListAthleteCatalog)
				academyAthlete.GET("/:lesson_id", academyHandler.GetAthleteLessonDetail)
				academyAthlete.PUT("/:lesson_id/completion", academyHandler.SetAthleteLessonCompletion)
				academyAthlete.PUT("/:lesson_id/checklist/:item_id", academyHandler.SetAthleteChecklistItemState)
			}
		}

		// Club: sortides, curses, modalitats, GPX i inscripcions internes (Èpica 7)
		clubGroup := ready.Group("/club")
		clubGroup.Use(authctx.RequireTenantUser())
		{
			clubGroup.GET("/events", clubHandler.ListEvents)
			clubGroup.GET("/events/:event_id", clubHandler.GetEvent)
			clubGroup.GET("/events/:event_id/modalities/:modality_id/gpx/track", clubHandler.GetModalityGPXTrack)
			clubGroup.GET("/events/:event_id/modalities/:modality_id/gpx", clubHandler.DownloadModalityGPX)
			clubGroup.GET("/events/:event_id/registrations", clubHandler.ListRegistrations)
			clubGroup.POST("/events/:event_id/registrations/me", clubHandler.RegisterCurrentUser)
			clubGroup.PUT("/events/:event_id/registrations/me", clubHandler.UpdateCurrentUserRegistration)
			clubGroup.DELETE("/events/:event_id/registrations/me", clubHandler.CancelCurrentUserRegistration)

			clubCoach := clubGroup.Group("")
			clubCoach.Use(authctx.RequireCoach())
			{
				clubCoach.POST("/events", clubHandler.CreateEvent)
				clubCoach.PUT("/events/:event_id", clubHandler.UpdateEvent)
				clubCoach.PATCH("/events/:event_id/status", clubHandler.UpdateEventStatus)
				clubCoach.DELETE("/events/:event_id", clubHandler.DeleteEvent)
				clubCoach.POST("/events/:event_id/cover", clubHandler.UploadEventCover)
				clubCoach.DELETE("/events/:event_id/cover", clubHandler.DeleteEventCover)

				clubCoach.POST("/events/:event_id/modalities", clubHandler.CreateModality)
				clubCoach.PATCH("/events/:event_id/modalities/reorder", clubHandler.ReorderModalities)
				clubCoach.PUT("/events/:event_id/modalities/:modality_id", clubHandler.UpdateModality)
				clubCoach.DELETE("/events/:event_id/modalities/:modality_id", clubHandler.DeleteModality)
				clubCoach.POST("/events/:event_id/modalities/:modality_id/gpx", clubHandler.UploadModalityGPX)
				clubCoach.DELETE("/events/:event_id/modalities/:modality_id/gpx", clubHandler.DeleteModalityGPX)

				clubCoach.PATCH("/events/:event_id/registrations/:registration_id", clubHandler.CoachUpdateRegistration)
				clubCoach.DELETE("/events/:event_id/registrations/:registration_id", clubHandler.CoachRemoveRegistration)
			}
		}

		// Gestió d'atletes per entrenadors (US-ATH-01..US-ATH-06)
		athletes := ready.Group("/athletes")
		athletes.Use(authctx.RequireCoach())
		{
			athletes.GET("", athleteHandler.ListAthletes)
			athletes.POST("", athleteHandler.CreateAthlete)
			athletes.GET("/:athlete_id", athleteHandler.GetAthlete)
			athletes.PATCH("/:athlete_id", athleteHandler.UpdateAthlete)
			athletes.PATCH("/:athlete_id/status", athleteHandler.UpdateAthleteStatus)
			athletes.GET("/:athlete_id/status-history", athleteHandler.ListAthleteStatusHistory)

			athletesAdmin := athletes.Group("")
			athletesAdmin.Use(authctx.RequireTenantAdmin())
			{
				athletesAdmin.POST("/:athlete_id/reassign-coach", athleteHandler.ReassignCoach)
				athletesAdmin.GET("/:athlete_id/billing", athleteHandler.GetAthleteBilling)
				athletesAdmin.PUT("/:athlete_id/billing", athleteHandler.UpdateAthleteBilling)
			}
		}
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		slog.Info("server_starting",
			slog.String("addr", srv.Addr),
			slog.String("log_format", cfg.LogFormat),
			slog.String("log_level", cfg.LogLevel),
			slog.Bool("metrics_token_configured", strings.TrimSpace(cfg.MetricsToken) != ""),
		)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server_listen_failed", slog.Any("error", err))
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	stop()
	slog.Info("shutdown_signal_received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Warn("http_shutdown_warning", slog.Any("error", err))
	}
	mailSvc.Shutdown(shutdownCtx)
	slog.Info("server_stopped")
}
