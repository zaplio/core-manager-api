package app

import (
	"context"
	"core-manager-api/internal/handler/rest"
	"core-manager-api/internal/provider"
	"core-manager-api/internal/repository"
	"core-manager-api/internal/service"
	"core-manager-api/util"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"zaplio/shared/constant"
)

// contactsSchema dijalankan saat startup (idempotent) untuk memastikan tabel kontak ada.
const contactsSchema = `
CREATE TABLE IF NOT EXISTS public.contacts (
	contact_id   uuid PRIMARY KEY,
	account_id   uuid NOT NULL,
	user_id      uuid NOT NULL,
	name         varchar(100) NOT NULL,
	phone_number varchar(20) NOT NULL,
	email        varchar(100),
	notes        text,
	is_active    boolean NOT NULL DEFAULT true,
	created_at   timestamptz NOT NULL DEFAULT now(),
	created_by   varchar(50),
	updated_at   timestamptz,
	deleted_at   timestamptz
);
CREATE INDEX IF NOT EXISTS idx_contacts_account_id ON public.contacts (account_id) WHERE deleted_at IS NULL;`

// tagsSchema dijalankan saat startup (idempotent) untuk memastikan tabel tags dan contact_tags ada.
const tagsSchema = `
CREATE TABLE IF NOT EXISTS public.tags (
	tag_id     uuid         PRIMARY KEY,
	user_id    uuid         NOT NULL,
	name       varchar(50)  NOT NULL,
	color      varchar(20),
	created_at timestamptz  NOT NULL DEFAULT now(),
	created_by varchar(50),
	updated_at timestamptz,
	deleted_at timestamptz
);
CREATE INDEX IF NOT EXISTS idx_tags_user_id ON public.tags (user_id) WHERE deleted_at IS NULL;
CREATE TABLE IF NOT EXISTS public.contact_tags (
	contact_id uuid        NOT NULL,
	tag_id     uuid        NOT NULL,
	created_at timestamptz NOT NULL DEFAULT now(),
	PRIMARY KEY (contact_id, tag_id)
);
CREATE INDEX IF NOT EXISTS idx_contact_tags_tag_id ON public.contact_tags (tag_id);`

// segmentsSchema dijalankan saat startup (idempotent) untuk memastikan tabel segments ada.
const segmentsSchema = `
CREATE TABLE IF NOT EXISTS public.segments (
	segment_id  uuid         PRIMARY KEY,
	user_id     uuid         NOT NULL,
	name        varchar(100) NOT NULL,
	description text,
	conditions  jsonb        NOT NULL DEFAULT '{}',
	created_at  timestamptz  NOT NULL DEFAULT now(),
	created_by  varchar(50),
	updated_at  timestamptz,
	deleted_at  timestamptz
);
CREATE INDEX IF NOT EXISTS idx_segments_user_id ON public.segments (user_id) WHERE deleted_at IS NULL;`

func Run(cfg *util.Config) {
	ctx := context.WithValue(context.Background(), constant.CtxReqIDKey, "MAIN")

	logger := provider.NewLogger()

	postgres, err := provider.NewPostgresConnection(ctx)
	if err != nil {
		logger.Errorfctx(provider.AppLog, ctx, false, "Failed connect to Postgres: %v", err)
		return
	}
	defer postgres.Close()

	if _, err := postgres.Exec(ctx, contactsSchema); err != nil {
		logger.Errorfctx(provider.AppLog, ctx, false, "Failed to ensure contacts schema: %v", err)
		return
	}
	logger.Infofctx(provider.AppLog, ctx, "Contacts schema ensured")

	if _, err := postgres.Exec(ctx, tagsSchema); err != nil {
		logger.Errorfctx(provider.AppLog, ctx, false, "Failed to ensure tags schema: %v", err)
		return
	}
	logger.Infofctx(provider.AppLog, ctx, "Tags schema ensured")

	if _, err := postgres.Exec(ctx, segmentsSchema); err != nil {
		logger.Errorfctx(provider.AppLog, ctx, false, "Failed to ensure segments schema: %v", err)
		return
	}
	logger.Infofctx(provider.AppLog, ctx, "Segments schema ensured")

	logger.Infofctx(provider.AppLog, ctx, "Application started")

	repo := repository.NewRepository(logger, postgres)
	svc := service.NewService(repo, logger)

	server := &http.Server{}
	go func() {
		app := rest.NewRest(logger, svc)
		addr := fmt.Sprintf(":%v", util.Configuration.Server.Port)
		server, err = app.CreateServer(addr)
		if err != nil {
			logger.Errorfctx(provider.AppLog, ctx, false, "Failed to create server: %v", err)
			return
		}

		logger.Infofctx(provider.AppLog, ctx, "Server running at: %s", addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Errorfctx(provider.AppLog, ctx, false, "Server error: %v", err)
		}
	}()

	shutdownCh := make(chan os.Signal, 1)
	signal.Notify(shutdownCh, os.Interrupt, syscall.SIGTERM)

	sig := <-shutdownCh
	logger.Infofctx(provider.AppLog, ctx, "Receiving signal: %s", sig)

	shutdownCtx, cancel := context.WithTimeout(ctx, util.Configuration.Server.ShutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Errorfctx(provider.AppLog, ctx, false, "Server shutdown error: %v", err)
	}
	logger.Infofctx(provider.AppLog, ctx, "Successfully stop Application.")
}
