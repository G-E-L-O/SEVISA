# SEVISA - Sistema de Votación Íntegra y Segura

SEVISA es una plataforma de votación electrónica distribuida de nivel crítico, diseñada con un enfoque en **Seguridad de Confianza Cero (Zero Trust)**, inmutabilidad de datos y transparencia auditable.

## 🏗️ Arquitectura del Sistema (Elite Hybrid)

```mermaid
graph TD
    User((Votante)) --> Kiosk[Flutter Native Kiosk]
    Auditor((Auditor)) --> Dashboard[React Audit Panel]
    
    subgraph "Docker Backend (Microservices)"
        Kiosk --> Gateway[API Gateway Go]
        Dashboard --> AuditSvc[Audit Service]
        
        Gateway --> AuthSvc[Auth Service]
        Gateway --> VoteSvc[Vote Service]
        VoteSvc --> Kafka{Apache Kafka}
        Kafka --> AuditSvc
        AuditSvc --> Postgres[(PostgreSQL)]
    end
```

## 🚀 Guía de Inicio Rápido (Máxima Robustez)

### 1. Requisitos de Sistema
Para este nivel de profesionalismo, necesitamos:
- **Docker Desktop**: Para el cerebro distribuido.
- **Flutter SDK**: [Descargar aquí](https://docs.flutter.dev/get-started/install/windows) (Para la terminal de votación).

### 2. Desplegar el Cerebro (Backend)
```bash
cd deploy
docker-compose up --build -d
```
Esto levanta toda la infraestructura de microservicios, seguridad y persistencia.

### 3. Ejecutar la Terminal de Votación (Flutter)
Una vez instalado Flutter:
```bash
cd frontend/kiosk
flutter pub get
flutter run -d windows # O el dispositivo que prefieras
```

### 4. Acceso al Panel de Auditoría
Simplemente abre `frontend/dashboard/index.html` en tu navegador para ver la cadena de bloques en tiempo real.

## 🔐 Características de Seguridad
- **Hash Chaining**: Cada voto está ligado al anterior matemáticamente.
- **Firmas Digitales**: Uso de ECDSA P-256 para cada transacción.
- **Aislamiento**: Cada componente corre en su propio contenedor seguro.

---
*Desarrollado bajo estándares profesionales de seguridad 2026.*
