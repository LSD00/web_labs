'use strict';

const STORAGE_KEY = 'rutea.lab10.order';
const selected = { soup: null, main: null, starter: null, drink: null, dessert: null };

function restoreOrder() {
    Object.keys(selected).forEach(category => selected[category] = null);
    let ids;
    try {
        ids = JSON.parse(localStorage.getItem(STORAGE_KEY) || '[]');
    } catch (error) {
        console.warn('Не удалось прочитать сохранённый заказ:', error);
        return;
    }
    if (!Array.isArray(ids)) return;
    ids.forEach(id => {
        const dish = dishes.find(item => item.id === id);
        if (dish && Object.hasOwn(selected, dish.category)) {
            selected[dish.category] = dish;
        }
    });
}

function selectedDishes() {
    return Object.values(selected).filter(Boolean);
}

function orderTotal() {
    return selectedDishes().reduce((total, dish) => total + dish.price, 0);
}

function saveOrder() {
    const ids = selectedDishes().map(dish => dish.id);
    if (ids.length) localStorage.setItem(STORAGE_KEY, JSON.stringify(ids));
    else localStorage.removeItem(STORAGE_KEY);
}

function clearOrder() {
    localStorage.removeItem(STORAGE_KEY);
    Object.keys(selected).forEach(category => selected[category] = null);
}

function showOrderNotification(message) {
    const dialog = document.createElement('dialog');
    dialog.className = 'order-notification';
    dialog.setAttribute('role', 'alertdialog');
    dialog.setAttribute('aria-labelledby', 'order-notification-message');
    const text = document.createElement('p');
    text.id = 'order-notification-message';
    text.textContent = message;
    const button = document.createElement('button');
    button.type = 'button';
    button.textContent = 'Окей 👌';
    button.autofocus = true;
    button.addEventListener('click', () => dialog.close());
    dialog.addEventListener('close', () => dialog.remove(), { once: true });
    dialog.append(text, button);
    document.body.append(dialog);
    dialog.showModal();
}
