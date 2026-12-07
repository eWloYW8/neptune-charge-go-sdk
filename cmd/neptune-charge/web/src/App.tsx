import { Navigate, Route, Routes } from 'react-router-dom'
import { Layout } from './components/Layout'
import { Home } from './pages/Home'
import { Charge } from './pages/Charge'
import { DevicePage } from './pages/Device'
import { CarCharging } from './pages/CarCharging'
import { ChargingDetail } from './pages/ChargingDetail'
import { Orders } from './pages/Orders'
import { OrderDetail } from './pages/OrderDetail'
import { Reservations } from './pages/Reservations'
import { Wallet, Refund } from './pages/Wallet'
import { Cards, CardRecharge } from './pages/Cards'
import { Invoices, InvoiceTitles } from './pages/Invoices'
import { Nearby } from './pages/Nearby'
import {
  FaultReports,
  Help,
  LanguageSettings,
  Me,
  Messages,
  NoticeSettings,
  TelephoneSettings,
} from './pages/Me'

export function App() {
  return (
    <Routes>
      <Route element={<Layout />}>
        <Route index element={<Home />} />
        <Route path="device" element={<DevicePage />} />
        <Route path="reservations" element={<Reservations />} />
        <Route path="charge" element={<Charge />} />
        <Route path="car" element={<CarCharging />} />
        <Route path="charging/:beginDate" element={<ChargingDetail />} />
        <Route path="orders" element={<Orders />} />
        <Route path="orders/:beginDate" element={<OrderDetail />} />
        <Route path="wallet" element={<Wallet />} />
        <Route path="wallet/refund" element={<Refund />} />
        <Route path="wallet/cards" element={<Cards />} />
        <Route path="wallet/cards/recharge" element={<CardRecharge />} />
        <Route path="invoices" element={<Invoices />} />
        <Route path="invoices/titles" element={<InvoiceTitles />} />
        <Route path="nearby" element={<Nearby />} />
        <Route path="me" element={<Me />} />
        <Route path="messages" element={<Messages />} />
        <Route path="messages/notice" element={<NoticeSettings />} />
        <Route path="messages/telephone" element={<TelephoneSettings />} />
        <Route path="settings/language" element={<LanguageSettings />} />
        <Route path="help" element={<Help />} />
        <Route path="faults" element={<FaultReports />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Route>
    </Routes>
  )
}
