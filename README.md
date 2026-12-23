# WeatherDash 🌤️

[![Go Report Card](https://goreportcard.com/badge/github.com/example/weatherdash)](https://goreportcard.com/report/github.com/example/weatherdash)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

WeatherDash is a production‑ready Go web dashboard that fetches current weather data from the **OpenWeatherMap API** and presents it via a clean JSON endpoint. It demonstrates:

- Clean architecture with separate configuration, API client, service, and HTTP layers
- Robust error handling and structured logging (Logrus)
- Environment based configuration (`.env` + `config.yaml`)
- Unit tests with `httptest`
- Modern Go practices (context, interfaces, dependency injection)

## Table of Contents

- [Installation](#installation)
- [Configuration](#configuration)
- [Running the Server](#running-the-server)
- [API Endpoints](#api-endpoints)
- [Testing](#testing)
- [License](#license)

## Installation

<!-- tiny readability tweak -->
