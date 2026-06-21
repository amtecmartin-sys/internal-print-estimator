# Internal Print Estimator

A Go-based internal quoting tool that converts our Excel estimating logic into a live application.

## Goals

- reproduce workbook quote outputs deterministically
- provide live quote entry and cost breakdown
- calculate sell price by target margin
- compare against historical jobs
- later add an AI helper layer for estimator questions

## Stack

- Go
- HTMX
- SQLite
- Docker

## Run locally

```bash
