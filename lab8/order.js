'use strict';

const panel = document.querySelector('.checkout-panel');
const checkoutLink = panel.querySelector('a');

function renderPanel() {
    panel.hidden = !selectedDishes().length;
    panel.querySelector('.order-total-value').textContent = `${orderTotal()} ₽`;
    const error = getOrderError(selected);
    if (error) {
        checkoutLink.removeAttribute('href');
        checkoutLink.setAttribute('aria-disabled', 'true');
        checkoutLink.setAttribute('tabindex', '-1');
    } else {
        checkoutLink.href = 'checkout.html';
        checkoutLink.setAttribute('aria-disabled', 'false');
        checkoutLink.removeAttribute('tabindex');
    }
    panel.querySelector('.checkout-hint').textContent = error;
}

function renderPage() {
    renderMenu();
    renderPanel();
}

document.querySelector('.lunch-main').addEventListener('click', event => {
    const button = event.target.closest('.dish button');
    if (!button) return;
    const dish = dishes.find(item => item.id === Number(button.closest('.dish').dataset.dish));
    if (!dish) return;
    const previous = selected[dish.category];
    selected[dish.category] = previous?.id === dish.id ? null : dish;
    try {
        saveOrder();
    } catch (error) {
        selected[dish.category] = previous;
        showOrderNotification('Не удалось сохранить выбор. Проверьте настройки браузера.');
        return;
    }
    document.querySelectorAll(`.menu-section[data-category="${dish.category}"] .dish`).forEach(card => {
        const isSelected = Number(card.dataset.dish) === selected[dish.category]?.id;
        card.classList.toggle('is-selected', isSelected);
        card.querySelector('button').setAttribute('aria-pressed', String(isSelected));
    });
    renderPanel();
});

window.addEventListener('pageshow', event => {
    if (event.persisted && dishes.length) {
        restoreOrder();
        renderPage();
    }
});
window.addEventListener('storage', event => {
    if ((event.key === STORAGE_KEY || event.key === null) && dishes.length) {
        restoreOrder();
        renderPage();
    }
});
