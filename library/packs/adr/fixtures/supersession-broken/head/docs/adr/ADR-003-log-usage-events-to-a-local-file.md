---
id: ADR-003
type: adr
title: Log usage events to a local file
status: superseded
owner: sam
date: 2026-09-20
---

## Context

We want to know which screens are used, without sending data anywhere.

## Decision

We append usage events to a local file that users can export.

## Consequences

No data leaves the phone. Nobody exports the file, so we learn little.

## Alternatives

An analytics service: sends data that users did not agree to share.
