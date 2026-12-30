import React, { useState, useEffect } from 'react';
import { Card } from 'primereact/card';
import { InputText } from 'primereact/inputtext';
import { InputNumber } from 'primereact/inputnumber';
import { Button } from 'primereact/button';
import { Message } from 'primereact/message';
import { Dialog } from 'primereact/dialog';
import { DataTable } from 'primereact/datatable';
import { Column } from 'primereact/column';
import { productService, orderService } from '../services/api';
import './Pages.css';

export default function AdminPanel({ onLogin, adminToken, isAdmin }) {
  const [token, setToken] = useState('');
  const [loginError, setLoginError] = useState(null);
  const [showLoginDialog, setShowLoginDialog] = useState(!isAdmin);

  // Product creation
  const [showProductDialog, setShowProductDialog] = useState(false);
  const [productName, setProductName] = useState('');
  const [productPrice, setProductPrice] = useState(0);
  const [productStock, setProductStock] = useState(0);
  const [productError, setProductError] = useState(null);
  const [productSuccess, setProductSuccess] = useState(false);

  // Orders management
  const [orders, setOrders] = useState([]);
  const [loadingOrders, setLoadingOrders] = useState(false);
  const [ordersError, setOrdersError] = useState(null);

  useEffect(() => {
    if (isAdmin) {
      loadAllOrders();
    }
  }, [isAdmin]);

  const handleLogin = (e) => {
    e.preventDefault();
    if (!token) {
      setLoginError('Token is required');
      return;
    }
    onLogin(token);
    setShowLoginDialog(false);
    setToken('');
  };

  const handleCreateProduct = async (e) => {
    e.preventDefault();

    if (!productName || productPrice < 0 || productStock < 0) {
      setProductError('Please fill in all fields correctly');
      return;
    }

    setProductError(null);
    setProductSuccess(false);

    try {
      await productService.create({
        name: productName,
        price: productPrice,
        stock: productStock,
      });

      setProductSuccess(true);
      setProductName('');
      setProductPrice(0);
      setProductStock(0);

      setTimeout(() => {
        setShowProductDialog(false);
        setProductSuccess(false);
      }, 2000);
    } catch (err) {
      setProductError('Failed to create product: ' + (err.response?.data?.message || err.message));
      console.error(err);
    }
  };

  const loadAllOrders = async () => {
    setLoadingOrders(true);
    setOrdersError(null);
    try {
      const response = await orderService.getAll();
      setOrders(response.data.data || []);
    } catch (err) {
      setOrdersError('Failed to load orders: ' + (err.response?.data?.message || err.message));
      console.error(err);
    } finally {
      setLoadingOrders(false);
    }
  };

  const statusTemplate = (rowData) => {
    const statusClass = `status-${rowData.status}`;
    return <span className={`status-badge ${statusClass}`}>{rowData.status}</span>;
  };

  const totalTemplate = (rowData) => {
    return `$${rowData.total.toFixed(2)}`;
  };

  const dateTemplate = (rowData) => {
    const date = new Date(rowData.created_at);
    return date.toLocaleString();
  };

  const itemsTemplate = (rowData) => {
    return `${rowData.items?.length || 0} items`;
  };

  if (!isAdmin) {
    return (
      <Card title="Admin Access" className="page-card">
        <Message
          severity="info"
          text="Enter your admin token to access the admin panel"
          style={{ marginBottom: '1rem' }}
        />

        <form onSubmit={handleLogin}>
          {loginError && <Message severity="error" text={loginError} style={{ marginBottom: '1rem' }} />}

          <div className="form-group">
            <label>Admin Token</label>
            <InputText
              value={token}
              onChange={(e) => setToken(e.target.value)}
              placeholder="Enter admin token"
              type="password"
            />
          </div>

          <Button label="Login" type="submit" className="p-button-warning" />
        </form>
      </Card>
    );
  }

  return (
    <div className="admin-panel">
      <Card title="Admin Dashboard" className="page-card">
        <div className="admin-actions">
          <Button
            label="Create Product"
            icon="pi pi-plus"
            onClick={() => setShowProductDialog(true)}
            className="p-button-success"
          />
          <Button
            label="Refresh Orders"
            icon="pi pi-refresh"
            onClick={loadAllOrders}
            loading={loadingOrders}
            className="p-button-info"
          />
        </div>
      </Card>

      <Card title="All Orders" className="page-card">
        {ordersError && <Message severity="error" text={ordersError} />}

        {loadingOrders && <div className="loading">Loading...</div>}

        {!loadingOrders && orders.length === 0 && (
          <Message severity="info" text="No orders yet" />
        )}

        {!loadingOrders && orders.length > 0 && (
          <DataTable value={orders} paginator rows={10} responsiveLayout="scroll">
            <Column field="id" header="Order ID" style={{ width: '150px' }}></Column>
            <Column field="email" header="Email"></Column>
            <Column body={itemsTemplate} header="Items"></Column>
            <Column body={totalTemplate} header="Total"></Column>
            <Column body={statusTemplate} header="Status"></Column>
            <Column body={dateTemplate} header="Created"></Column>
          </DataTable>
        )}
      </Card>

      <Dialog
        visible={showProductDialog}
        onHide={() => setShowProductDialog(false)}
        header="Create Product"
        modal
      >
        <form onSubmit={handleCreateProduct} className="product-form">
          {productError && <Message severity="error" text={productError} />}
          {productSuccess && <Message severity="success" text="Product created successfully!" />}

          <div className="form-group">
            <label>Product Name</label>
            <InputText
              value={productName}
              onChange={(e) => setProductName(e.target.value)}
              placeholder="e.g., Widget Pro"
              required
            />
          </div>

          <div className="form-group">
            <label>Price ($)</label>
            <InputNumber
              value={productPrice}
              onValueChange={(e) => setProductPrice(e.value)}
              min={0}
              minFractionDigits={2}
              maxFractionDigits={2}
              required
            />
          </div>

          <div className="form-group">
            <label>Initial Stock</label>
            <InputNumber
              value={productStock}
              onValueChange={(e) => setProductStock(e.value)}
              min={0}
              required
            />
          </div>

          <Button type="submit" label="Create" className="p-button-success" />
        </form>
      </Dialog>
    </div>
  );
}
