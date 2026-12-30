import React, { useState, useEffect } from 'react';
import { DataTable } from 'primereact/datatable';
import { Column } from 'primereact/column';
import { Card } from 'primereact/card';
import { Message } from 'primereact/message';
import { ProgressSpinner } from 'primereact/progressspinner';
import { InputText } from 'primereact/inputtext';
import { Button } from 'primereact/button';
import { orderService } from '../services/api';
import './Pages.css';

export default function OrdersList({ adminToken }) {
  const [orders, setOrders] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);
  const [searchEmail, setSearchEmail] = useState('');
  const [isAdmin] = useState(!!adminToken);

  useEffect(() => {
    if (isAdmin) {
      loadAllOrders();
    }
  }, [isAdmin]);

  const loadAllOrders = async () => {
    setLoading(true);
    setError(null);
    try {
      const response = await orderService.getAll();
      setOrders(response.data.data || []);
    } catch (err) {
      setError('Failed to load orders: ' + (err.response?.data?.message || err.message));
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  const handleSearch = async (e) => {
    e.preventDefault();
    if (!searchEmail) {
      setError('Please enter an email address');
      return;
    }

    setLoading(true);
    setError(null);
    try {
      const response = await orderService.getByEmail(searchEmail);
      setOrders(response.data.data || []);
    } catch (err) {
      setError('Failed to load orders: ' + (err.response?.data?.message || err.message));
      setOrders([]);
      console.error(err);
    } finally {
      setLoading(false);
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
    return (
      <ul style={{ margin: 0, paddingLeft: '1rem' }}>
        {(rowData.items || []).map((item, index) => (
          <li key={index}>
            {item.product_name} - {item.quantity} x ${item.price.toFixed(2)}
          </li>
        ))}
      </ul>
    );
  };

  return (
    <Card title={isAdmin ? 'All Orders' : 'Your Orders'} className="page-card">
      {!isAdmin && (
        <form onSubmit={handleSearch} className="search-form">
          <div className="form-group">
            <label>Search Orders by Email</label>
            <InputText
              value={searchEmail}
              onChange={(e) => setSearchEmail(e.target.value)}
              placeholder="Enter your email"
              type="email"
            />
          </div>
          <Button label="Search" type="submit" />
        </form>
      )}

      {error && <Message severity="error" text={error} style={{ marginBottom: '1rem' }} />}

      {loading && <ProgressSpinner />}

      {!loading && orders.length === 0 && (
        <Message severity="info" text={isAdmin ? 'No orders found' : 'No orders found for this email'} />
      )}

      {!loading && orders.length > 0 && (
        <DataTable value={orders} paginator rows={10} responsiveLayout="scroll">
          <Column field="id" header="Order ID" style={{ width: '150px' }}></Column>
          <Column field="email" header="Email"></Column>
          <Column body={itemsTemplate} header="Products"></Column>
          <Column body={totalTemplate} header="Total"></Column>
          <Column body={statusTemplate} header="Status"></Column>
          <Column body={dateTemplate} header="Created"></Column>
        </DataTable>
      )}
    </Card>
  );
}
