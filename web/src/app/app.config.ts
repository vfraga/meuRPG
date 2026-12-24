import {
  ApplicationConfig,
  ApplicationRef,
  ErrorHandler,
  Injector,
  inject,
  provideAppInitializer,
  provideBrowserGlobalErrorListeners,
} from '@angular/core';
import { MatIconRegistry } from '@angular/material/icon';
import { provideAnimationsAsync } from '@angular/platform-browser/animations/async';
import { TitleStrategy, provideRouter, withRouterConfig } from '@angular/router';

import { routes } from './app.routes';
import { AuthService } from './core/auth/auth.service';
import { SESSION_REFRESHER } from './core/auth/session-refresher';
import { preloadBrowserReporter } from './core/system/browser-report-loader';
import { ChunkReload, ChunkReloadErrorHandler } from './core/system/chunk-reload';
import { PageTitleStrategy } from './core/title/page-title';

export const appConfig: ApplicationConfig = {
  providers: [
    provideBrowserGlobalErrorListeners(),
    // A tab left open across a deploy cannot load the old lazy chunks: one reload, guarded in `history.state`.
    // Every failure reaches the ErrorHandler after the router has settled `history.state`: a lazy route
    // through the initial navigation's catch or the `unhandledrejection` listener, a `@defer` block directly.
    { provide: ErrorHandler, useClass: ChunkReloadErrorHandler },
    // Reads the reload marker before the router's first navigation rewrites `history.state`.
    provideAppInitializer(() => {
      inject(ChunkReload);
    }),
    // A guard that refuses the browser's back button puts the history back where it was (`computed`), instead of
    // replacing the entry of the page before with the page the person stayed on.
    provideRouter(routes, withRouterConfig({ canceledNavigationResolution: 'computed' })),
    // The error reporter is loaded ahead of any error: a tab older than a deploy cannot fetch it afterwards.
    provideAppInitializer(preloadBrowserReporter),
    // The transport asks the auth state to read `GetMe` again when a call answers `unauthenticated`; it cannot
    // import `AuthService` (which injects the transport), so it asks for this token.
    { provide: SESSION_REFRESHER, useExisting: AuthService },
    // Every page's title, in the tab and in the history (WCAG 2.4.2).
    { provide: TitleStrategy, useExisting: PageTitleStrategy },
    // Loads the animations runtime lazily, only if a component (e.g. a
    // Material overlay or ripple) actually asks for it.
    provideAnimationsAsync(),
    // Dialogs and sheets follow a map on browser full screen through `FullscreenOverlay` (core/ui), which the map pages
    // inject: providing the CDK's `FullscreenOverlayContainer` here put the whole CDK overlay in the initial bundle.
    // <mat-icon>name</mat-icon> defaults to Google's "Material Icons"
    // ligature font, which this app does not ship (no Google Fonts — see
    // docs/privacy.md). Point it at the self-hosted Material Symbols
    // font instead (index.html's <link>, copied into the build by
    // angular.json's assets entry).
    provideAppInitializer(() => {
      inject(MatIconRegistry).setDefaultFontSetClass('material-symbols-outlined');
    }),
    // A double-click never confirms a destructive inline action: every inline
    // confirmation ignores clicks for its first 500 ms (docs/design/README.md).
    // Loaded once the first page is drawn, out of the initial bundle: no confirmation is open before that, and one opened
    // while the file is on its way is guarded from the moment it arrives.
    provideAppInitializer(() => {
      const injector = inject(Injector);
      const app = inject(ApplicationRef);
      void app.whenStable().then(async () => {
        const { ConfirmGuard } = await import('./core/confirm-guard/confirm-guard');
        if (!app.destroyed) {
          injector.get(ConfirmGuard).start();
        }
      });
    }),
    // No root fallback for CharacterSheetSource / CharacterEditorSource /
    // CampaignCharactersSource / GameSessionSource on purpose: each is
    // provided at the route level, scoped to the pages that need it (see
    // campaign-detail.routes.ts, character-sheet.routes.ts,
    // character-editor.routes.ts) — importing their generated-client-backed
    // implementations here would pull meurpg.characters.v1 / rules.v1 /
    // play.v1's generated code into the eager bundle. A route reached
    // without its provider fails loudly (NG0201), on purpose: better a
    // clear DI error caught in review or in a test than a screen that
    // silently renders "unavailable" because a route config is wrong.
  ],
};
