import React, { useState, useEffect } from 'react';
import { TabMenu } from 'primereact/tabmenu';
import 'primereact/resources/themes/lara-light-blue/theme.css';
import 'primereact/resources/primereact.css';
import './App.css';
import ProductsList from './pages/ProductsList';
import OrdersList from './pages/OrdersList';
import CreateOrder from './pages/CreateOrder';
import AdminPanel from './pages/AdminPanel';
import Login from './pages/Login';
import { authService, getSession, SESSION_ENDED } from './services/api';

function App() {
  const [activeIndex, setActiveIndex] = useState(0);
  const [user, setUser] = useState(() => getSession()?.user || null);
  const isAdmin = user?.role === 'admin';

  useEffect(() => {
    const handleSessionEnded = () => {
      setUser(null);
      setActiveIndex(0);
    };
    window.addEventListener(SESSION_ENDED, handleSessionEnded);
    return () => window.removeEventListener(SESSION_ENDED, handleSessionEnded);
  }, []);

  const items = [
    { label: 'Products', icon: 'pi pi-fw pi-box' },
    { label: 'Create Order', icon: 'pi pi-fw pi-shopping-cart' },
    { label: isAdmin ? 'Orders' : 'My Orders', icon: 'pi pi-fw pi-list' },
    ...(isAdmin ? [{ label: 'Admin Panel', icon: 'pi pi-fw pi-shield' }] : []),
    { label: 'Logout', icon: 'pi pi-fw pi-sign-out' }
  ];

  const handleTabChange = (e) => {
    if (e.index === items.length - 1) {
      authService.logout().catch((err) => console.error(err));
      return;
    }
    setActiveIndex(e.index);
  };

  return (
    <div className="app-container">
      <header className="app-header">
        <div className="header-content">
          <h1>Inventory Order Management System</h1>
        </div>
      </header>

      <main className="app-main">
        {!user ? (
          <Login onLogin={(session) => setUser(session.user)} />
        ) : (
          <>
            <TabMenu model={items} activeIndex={activeIndex} onTabChange={handleTabChange} />

            <div className="tab-content">
              {activeIndex === 0 && <ProductsList />}
              {activeIndex === 1 && <CreateOrder />}
              {activeIndex === 2 && <OrdersList isAdmin={isAdmin} />}
              {activeIndex === 3 && isAdmin && <AdminPanel />}
            </div>
          </>
        )}
      </main>
    </div>
  );
}

export default App;
