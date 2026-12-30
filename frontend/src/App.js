import React, { useState } from 'react';
import { TabMenu } from 'primereact/tabmenu';
import 'primereact/resources/themes/lara-light-blue/theme.css';
import 'primereact/resources/primereact.css';
import './App.css';
import ProductsList from './pages/ProductsList';
import OrdersList from './pages/OrdersList';
import CreateOrder from './pages/CreateOrder';
import AdminPanel from './pages/AdminPanel';

function App() {
  const [activeIndex, setActiveIndex] = useState(0);
  const [adminMode, setAdminMode] = useState(false);
  const [adminToken, setAdminToken] = useState(localStorage.getItem('adminToken') || '');

  const items = adminMode
    ? [
        { label: 'Products', icon: 'pi pi-fw pi-box' },
        { label: 'Create Order', icon: 'pi pi-fw pi-shopping-cart' },
        { label: 'Orders', icon: 'pi pi-fw pi-list' },
        { label: 'Admin Panel', icon: 'pi pi-fw pi-shield' },
        { label: 'Logout', icon: 'pi pi-fw pi-sign-out' }
      ]
    : [
        { label: 'Products', icon: 'pi pi-fw pi-box' },
        { label: 'Create Order', icon: 'pi pi-fw pi-shopping-cart' },
        { label: 'My Orders', icon: 'pi pi-fw pi-list' },
        { label: 'Admin', icon: 'pi pi-fw pi-shield' }
      ];

  const handleTabChange = (e) => {
    if (adminMode && e.index === items.length - 1) {
      // Logout
      setAdminMode(false);
      setAdminToken('');
      localStorage.removeItem('adminToken');
      setActiveIndex(0);
      return;
    }
    setActiveIndex(e.index);
  };

  const handleAdminLogin = (token) => {
    setAdminToken(token);
    setAdminMode(true);
    localStorage.setItem('adminToken', token);
    setActiveIndex(0);
  };

  return (
    <div className="app-container">
      <header className="app-header">
        <div className="header-content">
          <h1>Inventory Order Management System</h1>
          <p>Stock integrity under high concurrency</p>
        </div>
      </header>

      <main className="app-main">
        <TabMenu model={items} activeIndex={activeIndex} onTabChange={handleTabChange} />

        <div className="tab-content">
          {!adminMode ? (
            <>
              {activeIndex === 0 && <ProductsList />}
              {activeIndex === 1 && <CreateOrder />}
              {activeIndex === 2 && <OrdersList />}
              {activeIndex === 3 && <AdminPanel onLogin={handleAdminLogin} />}
            </>
          ) : (
            <>
              {activeIndex === 0 && <ProductsList />}
              {activeIndex === 1 && <CreateOrder />}
              {activeIndex === 2 && <OrdersList adminToken={adminToken} />}
              {activeIndex === 3 && <AdminPanel adminToken={adminToken} isAdmin={true} />}
            </>
          )}
        </div>
      </main>
    </div>
  );
}

export default App;
