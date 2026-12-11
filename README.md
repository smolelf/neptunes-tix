# Neptune's Tix — Event Ticketing Platform & Admin Portal

A full-stack event ticketing ecosystem built with **Go (Golang)**, **PostgreSQL**, and **React Native (Expo)**. Neptune's Tix handles end-to-end event discovery, ticket purchasing, unique QR-code ticket issuance, and real-time duplicate-preventing check-in validation via a web admin portal.

---

## Live Preview & Mobile Demo

* **Web Admin Dashboard:** `https://neptunes-tix-six.vercel.app/` *(Demo Agent: `agent@test.com` / `agenttest123`)*
* **Go REST API Base URL:** `https://neptunes-tix.onrender.com` *(Free-tier container — allow ~30s for initial cold start)*

### Mobile App Preview (Expo Go)
Scan the QR code below with the **Expo Go** app (iOS / Android) to test the attendee mobile experience against the live backend:

| Expo Go Preview QR | Video Walkthrough |
| :---: | :---: |
| <img width="512" height="512" alt="eas-update" src="https://github.com/user-attachments/assets/ccc7e4d0-91dc-4853-aec5-9f654d84349f" /> | Video On progress |

* *Demo Existing Customer Account: `peter@test.com` / `petertest123`*
* *Feel free to create your own Customer Account and the the Mock Purchase API*

---

## Key Features

* **Cross-Platform Attendee Mobile App (React Native / Expo):** Browse upcoming events, select ticket tiers, simulate checkout, and store issued QR tickets in-app.
* **High-Concurrency Go REST API:** Modular Go backend handling authentication (JWT), ticket inventory locking to prevent overselling, and atomic QR validation.
* **Real-Time QR Ticket Validation (Admin Portal):** Web dashboard for organizers to create events, monitor ticket sales, and scan/validate attendee QR codes—automatically flagging `VALID`, `ALREADY_USED`, or `INVALID` tickets.
* **Containerized Architecture:** Full `Docker` and `Docker Compose` setup for reproducible local development with PostgreSQL.

---

## Tech Stack

* **Backend:** Go (Golang), RESTful API, JWT Authentication
* **Database:** ~~MySQL~~ PostgreSQL
* **Mobile App:** React Native, Expo
* **Admin Dashboard:** Web Portal (HTML/CSS/JS / React)
* **DevOps & Hosting:** Docker, Docker Compose, Render (API), Neon (PostgreSQL)

---

## Public API Endpoints (Quick Test)

Test the live Go + PostgreSQL backend directly from your terminal:

```bash
# 1. Fetch published events
curl -s [https://neptunes-tix.onrender.com/marketplace](https://neptunes-tix.onrender.com/marketplace) | jq
```
