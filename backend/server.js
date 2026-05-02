const express = require('express');
const cors = require('cors');
const bodyParser = require('body-parser');
const fs = require('fs-extra');
const path = require('path');

const app = express();
const PORT = 3000;
const DATA_DIR = path.join(__dirname, '../data');

// Membuat direktori data jika belum ada
if (!fs.existsSync(DATA_DIR)) {
    fs.mkdirSync(DATA_DIR, { recursive: true });
}

const ORDERS_FILE = path.join(DATA_DIR, 'orders.json');
const CUSTOMERS_FILE = path.join(DATA_DIR, 'customers.json');

// Inisialisasi file data jika belum ada
function initFile(filePath, defaultValue = []) {
    if (!fs.existsSync(filePath)) {
        fs.writeFileSync(filePath, JSON.stringify(defaultValue, null, 2));
    }
}

initFile(ORDERS_FILE, []);
initFile(CUSTOMERS_FILE, []);

app.use(cors());
app.use(bodyParser.json());
app.use(express.static('../frontend'));

// Helper function untuk membaca file
async function readFile(filePath) {
    try {
        const data = await fs.readFile(filePath, 'utf8');
        return JSON.parse(data);
    } catch (error) {
        console.error(`Error reading ${filePath}:`, error);
        return [];
    }
}

// Helper function untuk menulis file
async function writeFile(filePath, data) {
    try {
        await fs.writeFile(filePath, JSON.stringify(data, null, 2));
        return true;
    } catch (error) {
        console.error(`Error writing ${filePath}:`, error);
        return false;
    }
}

// Routes

// Orders
app.get('/api/orders', async (req, res) => {
    const orders = await readFile(ORDERS_FILE);
    res.json(orders);
});

app.get('/api/orders/:id', async (req, res) => {
    const orders = await readFile(ORDERS_FILE);
    const order = orders.find(o => o.id === parseInt(req.params.id));
    if (!order) {
        return res.status(404).json({ error: 'Order tidak ditemukan' });
    }
    res.json(order);
});

app.post('/api/orders', async (req, res) => {
    const { customerName, productName, quantity, price, status, notes } = req.body;
    
    if (!customerName || !productName || !quantity || !price) {
        return res.status(400).json({ error: 'Semua field wajib diisi' });
    }
    
    const orders = await readFile(ORDERS_FILE);
    const newOrder = {
        id: orders.length > 0 ? Math.max(...orders.map(o => o.id)) + 1 : 1,
        customerName,
        productName,
        quantity: parseInt(quantity),
        price: parseFloat(price),
        status: status || 'pending',
        notes: notes || '',
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString()
    };
    
    orders.push(newOrder);
    const success = await writeFile(ORDERS_FILE, orders);
    
    if (success) {
        res.status(201).json(newOrder);
    } else {
        res.status(500).json({ error: 'Gagal menyimpan order' });
    }
});

app.put('/api/orders/:id', async (req, res) => {
    const orders = await readFile(ORDERS_FILE);
    const orderId = parseInt(req.params.id);
    const orderIndex = orders.findIndex(o => o.id === orderId);
    
    if (orderIndex === -1) {
        return res.status(404).json({ error: 'Order tidak ditemukan' });
    }
    
    const { customerName, productName, quantity, price, status, notes } = req.body;
    
    orders[orderIndex] = {
        ...orders[orderIndex],
        customerName: customerName || orders[orderIndex].customerName,
        productName: productName || orders[orderIndex].productName,
        quantity: quantity !== undefined ? parseInt(quantity) : orders[orderIndex].quantity,
        price: price !== undefined ? parseFloat(price) : orders[orderIndex].price,
        status: status || orders[orderIndex].status,
        notes: notes || orders[orderIndex].notes,
        updatedAt: new Date().toISOString()
    };
    
    const success = await writeFile(ORDERS_FILE, orders);
    
    if (success) {
        res.json(orders[orderIndex]);
    } else {
        res.status(500).json({ error: 'Gagal memperbarui order' });
    }
});

app.delete('/api/orders/:id', async (req, res) => {
    const orders = await readFile(ORDERS_FILE);
    const filteredOrders = orders.filter(o => o.id !== parseInt(req.params.id));
    
    if (orders.length === filteredOrders.length) {
        return res.status(404).json({ error: 'Order tidak ditemukan' });
    }
    
    const success = await writeFile(ORDERS_FILE, filteredOrders);
    
    if (success) {
        res.json({ message: 'Order berhasil dihapus' });
    } else {
        res.status(500).json({ error: 'Gagal menghapus order' });
    }
});

// Customers
app.get('/api/customers', async (req, res) => {
    const customers = await readFile(CUSTOMERS_FILE);
    res.json(customers);
});

app.get('/api/customers/:id', async (req, res) => {
    const customers = await readFile(CUSTOMERS_FILE);
    const customer = customers.find(c => c.id === parseInt(req.params.id));
    if (!customer) {
        return res.status(404).json({ error: 'Customer tidak ditemukan' });
    }
    res.json(customer);
});

app.post('/api/customers', async (req, res) => {
    const { name, phone, email, address } = req.body;
    
    if (!name || !phone) {
        return res.status(400).json({ error: 'Nama dan nomor telepon wajib diisi' });
    }
    
    const customers = await readFile(CUSTOMERS_FILE);
    const newCustomer = {
        id: customers.length > 0 ? Math.max(...customers.map(c => c.id)) + 1 : 1,
        name,
        phone,
        email: email || '',
        address: address || '',
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString()
    };
    
    customers.push(newCustomer);
    const success = await writeFile(CUSTOMERS_FILE, customers);
    
    if (success) {
        res.status(201).json(newCustomer);
    } else {
        res.status(500).json({ error: 'Gagal menyimpan customer' });
    }
});

app.put('/api/customers/:id', async (req, res) => {
    const customers = await readFile(CUSTOMERS_FILE);
    const customerId = parseInt(req.params.id);
    const customerIndex = customers.findIndex(c => c.id === customerId);
    
    if (customerIndex === -1) {
        return res.status(404).json({ error: 'Customer tidak ditemukan' });
    }
    
    const { name, phone, email, address } = req.body;
    
    customers[customerIndex] = {
        ...customers[customerIndex],
        name: name || customers[customerIndex].name,
        phone: phone || customers[customerIndex].phone,
        email: email || customers[customerIndex].email,
        address: address || customers[customerIndex].address,
        updatedAt: new Date().toISOString()
    };
    
    const success = await writeFile(CUSTOMERS_FILE, customers);
    
    if (success) {
        res.json(customers[customerIndex]);
    } else {
        res.status(500).json({ error: 'Gagal memperbarui customer' });
    }
});

app.delete('/api/customers/:id', async (req, res) => {
    const customers = await readFile(CUSTOMERS_FILE);
    const filteredCustomers = customers.filter(c => c.id !== parseInt(req.params.id));
    
    if (customers.length === filteredCustomers.length) {
        return res.status(404).json({ error: 'Customer tidak ditemukan' });
    }
    
    const success = await writeFile(CUSTOMERS_FILE, filteredCustomers);
    
    if (success) {
        res.json({ message: 'Customer berhasil dihapus' });
    } else {
        res.status(500).json({ error: 'Gagal menghapus customer' });
    }
});

app.listen(PORT, () => {
    console.log(`Server berjalan di http://localhost:${PORT}`);
});