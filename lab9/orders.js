'use strict';

const categories = [
    ['soup_id', 'Суп'],
    ['main_course_id', 'Главное блюдо'],
    ['salad_id', 'Салат или стартер'],
    ['drink_id', 'Напиток'],
    ['dessert_id', 'Десерт']
];
const ordersTable = document.querySelector('#orders-table');
const ordersList = document.querySelector('#orders-list');
const state = document.querySelector('#history-state');
const notice = document.querySelector('#history-notice');
const retry = document.querySelector('#retry-orders');
const viewDialog = document.querySelector('#view-dialog');
const editDialog = document.querySelector('#edit-dialog');
const deleteDialog = document.querySelector('#delete-dialog');
const editForm = document.querySelector('#edit-order-form');
const editTime = editForm.elements.delivery_time;
const editError = document.querySelector('#edit-error');
const deleteError = document.querySelector('#delete-error');
const confirmDelete = document.querySelector('#confirm-delete');
let catalog = new Map();
let orders = [];
let activeOrder = null;
let busy = false;
let loading = false;

function formatDate(value) {
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return '—';
    return date.toLocaleDateString('ru-RU') + ' ' +
        date.toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' });
}

function deliveryText(order) {
    return order.delivery_type === 'by_time'
        ? (order.delivery_time || '—').slice(0, 5)
        : 'Как можно скорее (с 07:00 до 23:00)';
}

function composition(order) {
    return categories.filter(([field]) => order[field] != null).map(([field, label]) => ({
        label,
        dish: catalog.get(Number(order[field])),
        id: order[field]
    }));
}

function dishName(entry) {
    return entry.dish ? entry.dish.name : 'Блюдо №' + entry.id;
}

function totalText(entries) {
    if (entries.some(entry => !entry.dish)) return '—';
    return entries.reduce((sum, entry) => sum + entry.dish.price, 0) + ' ₽';
}

function element(tag, text) {
    const node = document.createElement(tag);
    if (text !== undefined) node.textContent = text;
    return node;
}

function setNotice(message, error = false) {
    notice.textContent = message;
    notice.classList.toggle('is-error', error);
}

const icons = {
    view: '<path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12Z"/><circle cx="12" cy="12" r="3"/>',
    edit: '<path d="m15 5 4 4M4 20l4-.8L20 7l-4-4L4 15l-1 5Z"/>',
    delete: '<path d="M3 6h18M8 6V3h8v3M5 6l1 15h12l1-15M10 10v7M14 10v7"/>'
};

function actionButton(action, label, order) {
    const button = element('button');
    button.type = 'button';
    button.className = 'history-action';
    button.dataset.action = action;
    button.title = label;
    button.setAttribute('aria-label', label + ' заказа №' + order.id);
    // Разметка иконок постоянна; данные API выводятся только через textContent.
    button.innerHTML = '<svg viewBox="0 0 24 24" aria-hidden="true">' + icons[action] + '</svg>';
    button.addEventListener('click', () => openOrder(action, order));
    return button;
}

function renderOrders() {
    orders.sort((a, b) => new Date(b.created_at) - new Date(a.created_at) || b.id - a.id);
    ordersList.replaceChildren();
    ordersTable.hidden = orders.length === 0;
    state.hidden = orders.length > 0;
    state.textContent = orders.length ? '' : 'У вас пока нет оформленных заказов.';
    orders.forEach((order, index) => {
        const entries = composition(order);
        const row = element('tr');
        row.append(
            element('td', index + 1),
            element('td', formatDate(order.created_at)),
            element('td', entries.map(dishName).join(', ') || '—'),
            element('td', totalText(entries)),
            element('td', deliveryText(order))
        );
        const actionsCell = element('td');
        const actions = element('div');
        actions.className = 'history-actions';
        actions.append(actionButton('view', 'Подробнее', order),
            actionButton('edit', 'Редактирование', order),
            actionButton('delete', 'Удаление', order));
        actionsCell.append(actions);
        row.append(actionsCell);
        ordersList.append(row);
    });
}

async function loadOrders() {
    if (loading) return;
    loading = true;
    retry.hidden = true;
    setNotice('');
    state.hidden = false;
    state.textContent = 'Загрузка заказов…';
    ordersTable.hidden = true;
    try {
        const [dishes, history] = await Promise.all([apiRequest('/dishes'), apiRequest('/orders')]);
        if (!Array.isArray(dishes) || !Array.isArray(history)) {
            throw new Error('Некорректный формат ответа сервера');
        }
        catalog = new Map(dishes.map(dish => [Number(dish.id), dish]));
        orders = history;
        renderOrders();
    } catch (error) {
        state.textContent = '';
        setNotice('Не удалось загрузить заказы: ' + error.message, true);
        retry.hidden = false;
    } finally {
        loading = false;
    }
}

function details(rows) {
    const list = element('dl');
    list.className = 'history-details';
    rows.forEach(([label, value]) => {
        list.append(element('dt', label), element('dd', value == null || value === '' ? '—' : value));
    });
    return list;
}

function compositionDetails(order) {
    const entries = composition(order);
    const rows = entries.map(entry => [
        entry.label,
        dishName(entry) + (entry.dish ? ' (' + entry.dish.price + ' ₽)' : '')
    ]);
    rows.push(['Стоимость заказа', totalText(entries)]);
    const wrapper = element('div');
    wrapper.append(element('h3', 'Состав заказа'), details(rows));
    return wrapper;
}

function syncDeliveryTime() {
    const byTime = editForm.elements.delivery_type.value === 'by_time';
    editTime.disabled = !byTime;
    editTime.required = byTime;
}

function openOrder(action, order) {
    if (busy) return;
    activeOrder = order;
    setNotice('');
    if (action === 'view') {
        const comment = element('p', order.comment || 'Нет комментария');
        comment.className = 'history-comment';
        document.querySelector('#view-content').replaceChildren(
            details([['Дата оформления', formatDate(order.created_at)]]),
            element('h3', 'Доставка'),
            details([
                ['Имя получателя', order.full_name],
                ['Адрес доставки', order.delivery_address],
                ['Время доставки', deliveryText(order)],
                ['Телефон', order.phone],
                ['Email', order.email],
                ['Рассылка', order.subscribe === 1 ? 'Да' : 'Нет']
            ]),
            element('h3', 'Комментарий'), comment, compositionDetails(order)
        );
        viewDialog.showModal();
    } else if (action === 'edit') {
        editForm.reset();
        editError.textContent = '';
        document.querySelector('#edit-created').textContent = formatDate(order.created_at);
        for (const field of ['full_name', 'email', 'phone', 'delivery_address', 'comment']) {
            editForm.elements[field].value = order[field] ?? '';
        }
        editForm.elements.delivery_type.value = order.delivery_type;
        editTime.value = (order.delivery_time || '').slice(0, 5);
        syncDeliveryTime();
        document.querySelector('#edit-composition').replaceChildren(compositionDetails(order));
        editDialog.showModal();
    } else if (action === 'delete') {
        deleteError.textContent = '';
        deleteDialog.showModal();
    }
}

function setBusy(dialog, value) {
    busy = value;
    dialog.querySelectorAll('button').forEach(button => button.disabled = value);
    dialog.setAttribute('aria-busy', String(value));
}

for (const dialog of [viewDialog, editDialog, deleteDialog]) {
    dialog.querySelectorAll('[data-close]').forEach(button => {
        button.addEventListener('click', () => { if (!busy) dialog.close(); });
    });
    dialog.addEventListener('cancel', event => {
        if (busy) event.preventDefault();
    });
}

editForm.addEventListener('change', syncDeliveryTime);
editForm.addEventListener('submit', async event => {
    event.preventDefault();
    if (busy || !activeOrder) return;
    const id = activeOrder.id;
    const fields = new FormData(editForm);
    const payload = {};
    for (const field of ['full_name', 'email', 'phone', 'delivery_address', 'comment']) {
        payload[field] = fields.get(field).trim();
    }
    payload.delivery_type = fields.get('delivery_type');
    payload.delivery_time = payload.delivery_type === 'by_time' ? fields.get('delivery_time') : null;
    editError.textContent = '';
    setBusy(editDialog, true);
    try {
        const updated = await apiRequest('/orders/' + id, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        });
        orders = orders.map(order => order.id === id ? updated : order);
        editDialog.close();
        renderOrders();
        setNotice('Заказ успешно изменён.');
    } catch (error) {
        editError.textContent = 'Не удалось изменить заказ: ' + error.message;
    } finally {
        setBusy(editDialog, false);
    }
});

confirmDelete.addEventListener('click', async () => {
    if (busy || !activeOrder) return;
    const id = activeOrder.id;
    deleteError.textContent = '';
    setBusy(deleteDialog, true);
    try {
        await apiRequest('/orders/' + id, { method: 'DELETE' });
        orders = orders.filter(order => order.id !== id);
        deleteDialog.close();
        renderOrders();
        setNotice('Заказ успешно удалён.');
    } catch (error) {
        deleteError.textContent = 'Не удалось удалить заказ: ' + error.message;
    } finally {
        setBusy(deleteDialog, false);
    }
});

retry.addEventListener('click', loadOrders);
window.addEventListener('pageshow', event => {
    if (event.persisted && !busy && !document.querySelector('dialog[open]')) loadOrders();
});
loadOrders();
