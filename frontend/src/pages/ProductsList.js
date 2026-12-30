import React, { useState, useEffect } from 'react';
import { DataTable } from 'primereact/datatable';
import { Column } from 'primereact/column';
import { Card } from 'primereact/card';
import { Message } from 'primereact/message';
import { ProgressSpinner } from 'primereact/progressspinner';
import { productService } from '../services/api';
import './Pages.css';

export default function ProductsList() {
  const [products, setProducts] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    loadProducts();
  }, []);

  const loadProducts = async () => {
    setLoading(true);
    setError(null);
    try {
      const response = await productService.getAvailable();
      setProducts(response.data.data || []);
    } catch (err) {
      setError('Failed to load products: ' + (err.response?.data?.message || err.message));
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  const priceTemplate = (rowData) => {
    return `$${rowData.price.toFixed(2)}`;
  };

  const stockTemplate = (rowData) => {
    const isLowStock = rowData.stock < 5;
    return (
      <span className={isLowStock ? 'stock-low' : 'stock-available'}>
        {rowData.stock} units
      </span>
    );
  };

  return (
    <Card title="Available Products" className="page-card">
      {loading && <ProgressSpinner />}

      {error && <Message severity="error" text={error} />}

      {!loading && products.length === 0 && (
        <Message severity="info" text="No products available" />
      )}

      {!loading && products.length > 0 && (
        <DataTable value={products} paginator rows={10} responsiveLayout="scroll">
          <Column field="name" header="Product Name" sortable filter></Column>
          <Column field="price" header="Price" body={priceTemplate} sortable></Column>
          <Column field="stock" header="Stock" body={stockTemplate} sortable></Column>
        </DataTable>
      )}
    </Card>
  );
}
