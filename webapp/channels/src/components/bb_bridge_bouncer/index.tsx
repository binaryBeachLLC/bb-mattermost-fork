// Copyright (c) 2026-present binarybeach, LLC. All Rights Reserved.
// See LICENSE.txt for license information.
//
// /login route bouncer — replaces Mattermost's native LoginController on
// the bare `/login` path with a hard redirect to the binarybeachio platform
// auth-bridge. Subpaths (`/login/desktop`, `/login/sso/saml`,
// `/login/gitlab/complete`, etc.) pass through to the native LoginController
// unchanged.
//
// Why: Traefik's `mattermost-signin-redirect` middleware catches HTTP
// requests to /login but Mattermost's React webapp does CLIENT-SIDE
// navigation to /login (e.g., on logout, on session expiry handlers,
// on auth-required redirects from app code). Those don't hit Traefik so
// the user ends up at Mattermost's native sign-in form.
//
// Mirrors the BridgeBouncer pattern in bb-activepieces-fork
// (packages/web/src/app/routes/bridge-bouncer.tsx) — pioneered there
// when AP discovered the SPA-navigation case during platform-architecture
// pivot debugging (commit fb72da5c).
//
// This component runs CLIENT-SIDE, so it catches the SPA-navigation case.
// On mount (when the path is bare `/login` or `/login/`), it does
// `window.location.href = <bridge-url>` — that IS a hard navigation, so
// the next round-trip flows through Traefik cleanly.
//
// Recovery: append `?recovery=1` to /login to bypass the bouncer and
// render the native LoginController instead. Documented in
// `binarybeachio/docs/services/mattermost/migration-plan.md`
// §"Break-glass recovery". The native form supports email+password sign-in
// for bb-admin (the operator's break-glass account).
//
// Subpath behavior: `/login/desktop` (Desktop App external auth flow),
// `/login/sso/saml`, `/login/gitlab/complete` (OIDC callback), etc. ALL
// pass through to LoginController unchanged. The bouncer only intercepts
// when the pathname is exactly `/login` or `/login/`.

import React, {useEffect, lazy, Suspense} from 'react';
import {useLocation} from 'react-router-dom';
import type {RouteComponentProps} from 'react-router-dom';

import LoadingScreen from 'components/loading_screen';

// Lazy-load LoginController to preserve the code-splitting that root.tsx's
// original `lazy(() => import('components/login/login'))` was achieving.
// Eager-importing here would fold the LoginController bundle into the main
// chunk and undo that perf optimization.
const LoginController = lazy(() => import('components/login/login'));

const BRIDGE_HANDOFF_URL = 'https://bridge.binarybeach.io/handoff';
const APP_TYPE = 'mattermost';

// Match exactly `/login` and `/login/` — NOT subpaths like `/login/desktop`
// or `/login/gitlab/complete`. The trailing-slash variant exists because some
// React Router push() calls preserve a trailing slash and some don't.
function isBareLoginPath(pathname: string): boolean {
    return pathname === '/login' || pathname === '/login/';
}

// Accept the same RouteComponentProps that LoginController accepts so this
// is a drop-in replacement for `<HFRoute path={'/login'} component={Login} />`.
const BBLoginBouncer: React.FC<RouteComponentProps> = (routeProps) => {
    const location = useLocation();
    const params = new URLSearchParams(location.search);
    const recovery = params.get('recovery') === '1';
    const isBare = isBareLoginPath(location.pathname);

    useEffect(() => {
        if (recovery) {
            return;
        }
        if (!isBare) {
            return;
        }
        const rd = encodeURIComponent(window.location.origin + '/');
        window.location.href = `${BRIDGE_HANDOFF_URL}?app=${APP_TYPE}&rd=${rd}`;
    }, [recovery, isBare]);

    // Subpaths and recovery mode → render the native login component as
    // Mattermost shipped it. Suspense fallback matches the pattern
    // makeAsyncComponent uses elsewhere in root.tsx.
    if (recovery || !isBare) {
        return (
            <Suspense fallback={<LoadingScreen/>}>
                <LoginController {...routeProps}/>
            </Suspense>
        );
    }

    // Bare /login path — redirecting to the bridge. Show a loading state
    // while the browser handles the navigation.
    return <LoadingScreen/>;
};

export default BBLoginBouncer;
