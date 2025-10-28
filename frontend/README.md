# Cold Storage WMS Frontend

A React TypeScript application for managing warehouse operations in a cold storage facility.

## Features

### 🚚 Transfer Management
- **Create Transfer Requests**: Form to request pallet movements between locations
- **Transfer Detail View**: Real-time status tracking with timeline visualization
- **Status Progression**: REQUESTED → ACCEPTED → COMPLETED workflow
- **Role-based Actions**: Different permissions for operators vs supervisors

### 🌡️ Temperature Monitoring
- **Real-time Alerts**: Live temperature monitoring with status badges
- **Alert Filtering**: Filter by NORMAL, WARNING, or CRITICAL status
- **Statistics Dashboard**: Overview of room statuses and alert counts
- **Auto-refresh**: Continuous monitoring with periodic updates

### 📊 Dashboard
- **Quick Stats**: Overview of active transfers and system status
- **Integrated Views**: Combined transfer creation and temperature monitoring

## Tech Stack

- **React 18** with TypeScript
- **React Router** for navigation
- **Custom Hooks** for API calls and polling
- **CSS3** with custom styling (no external UI library to keep it lightweight)
- **Mock Data** for development and testing

## Architecture

The application follows modern React patterns:

```
src/
├── components/          # Reusable UI components
│   ├── Common.tsx      # Shared components (LoadingSpinner, ErrorMessage, etc.)
│   ├── CreateTransfer.tsx
│   ├── TransferDetail.tsx
│   └── TemperatureAlerts.tsx
├── hooks/              # Custom React hooks
│   ├── useApi.ts       # Generic API calls with error handling
│   └── usePoll.ts      # Polling functionality for real-time updates
├── pages/              # Page-level components
│   ├── DashboardPage.tsx
│   ├── CreateTransferPage.tsx
│   ├── TransferDetailPage.tsx
│   └── TemperatureAlertsPage.tsx
├── types/              # TypeScript type definitions
├── utils/              # Constants and utility functions
├── data/               # Mock data for development
└── App.tsx             # Main application component
```

## Getting Started

### Prerequisites
- Node.js 16+ 
- npm or yarn

### Installation

1. **Install dependencies**:
   ```bash
   npm install
   ```

2. **Start the development server**:
   ```bash
   npm start
   ```

3. **Open your browser** and navigate to `http://localhost:3000`

### Available Scripts

- `npm start` - Runs the app in development mode
- `npm build` - Builds the app for production
- `npm test` - Launches the test runner
- `npm eject` - Ejects from Create React App (one-way operation)

## Usage

### Creating a Transfer
1. Navigate to "Create Transfer" in the navigation
2. Fill in the pallet ID and select from/to locations
3. Submit the form
4. The system will validate capacity and create the transfer request

### Monitoring Transfers
1. After creating a transfer, note the Transfer ID
2. Navigate to `/transfers/{id}` or use the transfer detail link
3. View real-time status updates
4. Supervisors can accept/complete transfers using action buttons
5. Timeline shows complete history of status changes

### Temperature Alerts
1. Navigate to "Temperature Alerts"
2. View current temperature status for all cold rooms
3. Filter alerts by status (NORMAL/WARNING/CRITICAL)
4. Monitor rooms outside the -20°C to -16°C range
5. View duration of temperature deviations

## Configuration

### Environment Variables
Create a `.env` file in the root directory for configuration:

```env
REACT_APP_API_URL=http://localhost:8080
```

### Mock Data
The application uses mock data for temperature alerts located in `src/data/mockAlerts.json`. You can modify this file to test different scenarios.

## API Integration

The frontend is designed to work with the Go backend Transfer Service. It expects the following endpoints:

- `POST /transfers` - Create transfer request
- `GET /transfers/{id}` - Get transfer details  
- `POST /transfers/{id}/accept` - Accept transfer (supervisor only)
- `POST /transfers/{id}/complete` - Complete transfer (supervisor only)
- `GET /alerts` - Get temperature alerts (mock endpoint)

### Authentication
Currently uses mock JWT tokens. In production, integrate with your authentication system:

```typescript
// In useApi.ts, replace MOCK_TOKEN with real authentication
const token = getAuthToken(); // Your auth implementation
```

## Key Features Implementation

### 🔄 Real-time Updates
- Polls transfer status every 5 seconds using custom `usePoll` hook
- Temperature alerts refresh every 30 seconds
- Visual loading indicators for better UX

### 🛡️ Error Handling
- Comprehensive error states for network failures
- Form validation with user-friendly messages
- Graceful degradation when services are unavailable

### 📱 Responsive Design
- Mobile-friendly interface
- Responsive grid layouts
- Touch-friendly buttons and inputs

### ♿ Accessibility
- ARIA labels and roles
- Keyboard navigation support
- Screen reader compatible
- High contrast status indicators

## Development Trade-offs

Given the 2-hour time constraint, some simplifications were made:

### ✅ Implemented
- Complete UI for all required features
- Custom hooks for API calls and polling
- Error and loading states
- Mock data integration
- TypeScript type safety
- Responsive design

### 🔄 Simplified for MVP
- **Authentication**: Mock JWT instead of full auth flow
- **State Management**: Local state instead of Redux/Context
- **Testing**: No unit tests (would add Jest/RTL in production)
- **Styling**: Custom CSS instead of styled-components/Tailwind
- **Backend Integration**: Mock responses for rapid development

### 🚀 Production Enhancements
For a production deployment, consider:

- Real authentication with JWT refresh tokens
- Global state management (Redux Toolkit or Zustand)
- Comprehensive test coverage
- Error boundary components
- Performance optimizations (React.memo, useMemo)
- Progressive Web App features
- Internationalization (i18n)

## Browser Support

- Chrome 90+
- Firefox 88+
- Safari 14+
- Edge 90+

## Contributing

1. Follow the existing code structure and naming conventions
2. Add TypeScript types for all new features
3. Include error handling for all API calls
4. Test responsiveness on different screen sizes
5. Update this README for any new features or setup changes

## Architecture Decisions

### Custom Hooks Pattern
Used custom hooks (`useApi`, `usePoll`) for separation of concerns and reusability across components.

### Component Structure
Organized components by feature rather than by type, making the codebase more scalable.

### Polling Strategy
Implemented client-side polling for real-time updates. In production, consider WebSocket connections for better performance.

### Error Handling
Implemented consistent error handling patterns with user-friendly messages and recovery options.

---

Built with ❄️ for Cold Storage WMS - Technical Assessment