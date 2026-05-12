# fractionalERP

ERP lleuger dissenyat per a empreses petites i freelancers que necessiten gestionar clients, vendes, temps i finances sense la complexitat dels ERPs tradicionals.

## 🏗️ Stack tecnològic

| Capa | Tecnologia |
|------|-----------|
| **Backend** | Go (Golang) |
| **Frontend** | TypeScript + Vue.js 3 + PrimeVue |
| **Base de dades** | PostgreSQL |

## 📦 Mòduls

### CRM
Gestió de leads i oportunitats comercials.
- Leads amb estat (nou, contactat, qualificat, tancat)
- Accions comercials (trucades, reunions, correus)
- Calendari d'activitats

### Vendes
Cicle complet de venda.
- Fitxes de clients
- Propostes comercials / pressupostos
- Factures de venda
- Seguiment de cobraments (cobrat / pendent)

### Temps
Registre d'hores treballades.
- Imputació d'hores per client i projecte
- Resum de dedicació per període

### Documents
Gestió documental bàsica.
- Informes entregats als clients
- Plantilles de documents reutilitzables

### Compres
Gestió simplificada de compres.
- Fitxes de proveïdors
- Factures de compra

### Finances
Flux de caixa simplificat.
- Visió cobrat vs pendent
- Resum de tresoreria

## 📁 Estructura del projecte

```
fractionalERP/
├── backend/          # API REST amb Go
│   ├── cmd/          # Punt d'entrada de l'aplicació
│   ├── internal/     # Lògica de negoci i repositoris
│   ├── pkg/          # Paquets compartits
│   └── go.mod
├── frontend/         # SPA amb Vue.js 3
│   ├── src/
│   │   ├── modules/  # Mòduls funcionals (crm, vendes, temps...)
│   │   ├── shared/   # Components i utilitats compartides
│   │   └── App.vue
│   └── package.json
└── README.md
```

## 🚀 Començar

### Requisits previs
- Go 1.22+
- Node.js 20+
- PostgreSQL 16+

### Backend
```bash
cd backend
go mod tidy
go run cmd/server/main.go
```

### Frontend
```bash
cd frontend
npm install
npm run dev
```

## 📄 Llicència

Aquest projecte està sota la llicència MIT. Consulta el fitxer [LICENSE](LICENSE) per a més detalls.
