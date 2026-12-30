import React, { useState, useEffect } from 'react';
import { Button } from 'primereact/button';
import { InputNumber } from 'primereact/inputnumber';
import { InputText } from 'primereact/inputtext';
import { Card } from 'primereact/card';
import { Message } from 'primereact/message';
import { DataTable } from 'primereact/datatable';
import { Column } from 'primereact/column';
import { Dialog } from 'primereact/dialog';
import { Dropdown } from 'primereact/dropdown';
import { productService, orderService } from '../services/api';
import './Pages.css';

export default function CreateOrder() {
  const [email, setEmail] = useState('');
  const [availableProducts, setAvailableProducts] = useState([]);
  const [selectedProduct, setSelectedProduct] = useState(null);
  const [quantity, setQuantity] = useState(1);
  const [orderItems, setOrderItems] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);
  const [success, setSuccess] = useState(false);
  const [createdOrder, setCreatedOrder] = useState(null);
  const [showDialog, setShowDialog] = useState(false);

  useEffect(() => {
    loadProducts();
  }, []);

  const loadProducts = async () => {
    try {
      const response = await productService.getAvailable();
      setAvailableProducts(response.data.data || []);
    } catch (err) {
      console.error('Failed to load products:', err);
    }
  };

  const addItem = () => {
    if (!selectedProduct || quantity <= 0) {
      setError('Please select a product and enter a valid quantity');
      return;
    }

    const existingItem = orderItems.find(item => item.product_id === selectedProduct.id);
    if (existingItem) {
      setOrderItems(orderItems.map(item =>
        item.product_id === selectedProduct.id
          ? { ...item, quantity: item.quantity + quantity }
          : item
      ));
    } else {
      setOrderItems([...orderItems, {
        product_id: selectedProduct.id,
        product_name: selectedProduct.name,
        quantity: quantity,
        price: selectedProduct.price,
      }]);
    }

    setSelectedProduct(null);
    setQuantity(1);
    setError(null);
  };

  const removeItem = (index) => {
    setOrderItems(orderItems.filter((_, i) => i !== index));
  };

  const handleSubmit = async (e) => {
    e.preventDefault();

    if (!email || orderItems.length === 0) {
      setError('Email and at least one item are required');
      return;
    }

    setLoading(true);
    setError(null);
    setSuccess(false);

    try {
      const orderData = {
        email: email,
        items: orderItems.map(item => ({
          product_id: item.product_id,
          quantity: item.quantity,
        })),
      };

      const response = await orderService.create(orderData);
      setSuccess(true);
      setCreatedOrder(response.data.data);
      setShowDialog(true);

      // Reset form
      setEmail('');
      setOrderItems([]);
      setSelectedProduct(null);
      setQuantity(1);

      // Reload products
      await loadProducts();
    } catch (err) {
      const errorMessage = err.response?.data?.message || err.message;
      setError('Failed to create order: ' + errorMessage);
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  const calculateTotal = () => {
    return orderItems.reduce((total, item) => total + (item.price * item.quantity), 0).toFixed(2);
  };

  const itemTemplate = (rowData) => {
    return `${rowData.quantity} x $${rowData.price.toFixed(2)} = $${(rowData.quantity * rowData.price).toFixed(2)}`;
  };

  return (
    <Card title="Create Order" className="page-card">
      <form onSubmit={handleSubmit}>
        {error && <Message severity="error" text={error} style={{ marginBottom: '1rem' }} />}

        <div className="form-group">
          <label>Email Address</label>
          <InputText
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            placeholder="customer@example.com"
            type="email"
            required
          />
        </div>

        <div className="form-group">
          <label>Select Product</label>
          <Dropdown
            value={selectedProduct}
            onChange={(e) => setSelectedProduct(e.value)}
            options={availableProducts}
            optionLabel="name"
            placeholder="Select a product"
          />
        </div>

        <div className="form-group">
          <label>Quantity</label>
          <InputNumber
            value={quantity}
            onValueChange={(e) => setQuantity(e.value)}
            min={1}
            max={1000}
          />
        </div>

        <Button type="button" label="Add Item" onClick={addItem} className="p-button-info" />

        {orderItems.length > 0 && (
          <div className="order-items">
            <h3>Order Items</h3>
            <DataTable value={orderItems}>
              <Column field="product_name" header="Product"></Column>
              <Column field="quantity" header="Qty"></Column>
              <Column body={itemTemplate} header="Subtotal"></Column>
              <Column
                body={(rowData, { rowIndex }) => (
                  <Button
                    type="button"
                    icon="pi pi-trash"
                    onClick={() => removeItem(rowIndex)}
                    className="p-button-rounded p-button-danger"
                  />
                )}
                style={{ width: '100px' }}
              ></Column>
            </DataTable>

            <div className="order-total">
              <strong>Total: ${calculateTotal()}</strong>
            </div>

            <Button
              type="submit"
              label="Create Order"
              loading={loading}
              className="p-button-success"
            />
          </div>
        )}
      </form>

      <Dialog
        visible={showDialog}
        onHide={() => setShowDialog(false)}
        header="Order Created Successfully"
        modal
      >
        {createdOrder && (
          <div>
            <Message severity="success" text={`Order #${createdOrder.id} created successfully!`} />
            <div className="order-details">
              <p><strong>Email:</strong> {createdOrder.email}</p>
              <p><strong>Total:</strong> ${createdOrder.total.toFixed(2)}</p>
              <p><strong>Status:</strong> {createdOrder.status}</p>
            </div>
          </div>
        )}
      </Dialog>
    </Card>
  );
}
