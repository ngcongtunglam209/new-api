# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Paying customers in Vietnam who buy AI model access instead of subscribing to each provider directly. They sign up, top up their balance with a redeem code, create an API key, and call models from their own apps, tools or agents through one OpenAI-compatible endpoint. The operator (one person) runs the deployment and its admin console.

## Product Purpose

LamAPI (https://lamapi.tech) resells access to many AI providers (OpenAI, Claude, Gemini and others) behind one API, billed per use from a prepaid balance. Success: customers get a working key in minutes, pay less than buying direct, and can see what each call cost.

## Positioning

Built for the Vietnamese market: Vietnamese-first interface and support, and prices lower than buying from providers directly or from competing resellers.

## Operating Context

- Customer journey: register → verify email → redeem a top-up code → create a token/API key → call the gateway → check usage logs and remaining quota.
- Top-up is by redeem code only (the built-in redemption feature); no in-app card, bank or e-wallet payment.
- Account emails (verification, password reset, security notices, low-quota alerts) go out over SMTP with the shared HTML frame in `common/email.go`.
- The operator works in the admin console: channels, model pricing, users, redeem codes, settings.

## Capabilities and Constraints

- Runs on a fork (`custom` branch) of the open-source new-api project (AGPL-3.0). The upstream project's name and attributions are protected by project policy (see `AGENTS.md`) and must not be removed from code. LamAPI branding is applied through runtime settings (system name, logo, footer, home page content), not by editing upstream identity.
- Keep changes small and mergeable with upstream; prefer settings and isolated additions over rewrites of shared files.
- Frontend: React 19, TypeScript, Tailwind CSS 4 in `web/`, with i18n for en, zh, zh-TW, fr, ru, ja, vi. Vietnamese is the primary language for customers.
- Open: logo file is not recorded yet; the brand name is the only confirmed identity asset.

## Brand Commitments

- Name: LamAPI. Domain: lamapi.tech.
- Language: Vietnamese first.

## Evidence on Hand

- None recorded: no customer count, testimonials, price comparisons or uptime figures. Do not invent prices, discounts, savings percentages, customer numbers or reviews; real prices come from the admin pricing settings.

## Product Principles

1. Get a customer from sign-up to a working key with as few steps as possible.
2. Be clear about money: balance, price per model and cost per call are always findable.
3. Speak Vietnamese naturally; translated-sounding copy loses trust.
4. Stay close to upstream so updates keep flowing.
