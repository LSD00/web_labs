'use strict';

const orderForm = document.querySelector('.order-form');
const orderStatus = orderForm.querySelector('.order-status');
const orderCards = document.querySelector('#order-dishes');
const timeInput = orderForm.elements.delivery_time;
const submitButton = orderForm.querySelector('[type="submit"]');
const fieldNames = {
    soup: 'soup_id', main: 'main_course_id', starter: 'salad_id',
    drink: 'drink_id', dessert: 'dessert_id'
};
const emptyTexts = {
    soup: 'Не выбран', main: 'Не выбрано', starter: 'Не выбран',
    drink: 'Не выбран', dessert: 'Не выбран'
};
let submitting = false;
let loaded = false;

function renderPage() {
    loaded = true;
    orderCards.replaceChildren();
    selectedDishes().forEach(dish => orderCards.append(createDishCard(dish, true)));
    document.querySelector('#empty-cart').hidden = selectedDishes().length > 0;
    document.querySelectorAll('.order-entry[data-category]').forEach(entry => {
        const category = entry.dataset.category;
        const dish = selected[category];
        entry.querySelector('.chosen-dish').textContent = dish
            ? `${dish.name} ${dish.price} ₽` : emptyTexts[category];
    });
    document.querySelector('.order-total-value').textContent = `${orderTotal()} ₽`;
    submitButton.disabled = submitting;
}

orderCards.addEventListener('click', event => {
    const button = event.target.closest('.dish button');
    if (!button || submitting) return;
    const dish = dishes.find(item => item.id === Number(button.closest('.dish').dataset.dish));
    if (!dish) return;
    const previous = selected[dish.category];
    selected[dish.category] = null;
    try {
        saveOrder();
    } catch (error) {
        selected[dish.category] = previous;
        showOrderNotification('Не удалось сохранить выбор.');
        return;
    }
    orderStatus.textContent = '';
    renderPage();
});

function syncDeliveryTime() {
    const byTime = orderForm.elements.delivery_type.value === 'by_time';
    timeInput.disabled = !byTime;
    timeInput.required = byTime;
    timeInput.setCustomValidity('');
}
orderForm.addEventListener('change', syncDeliveryTime);
timeInput.addEventListener('input', () => timeInput.setCustomValidity(''));
orderForm.addEventListener('reset', () => {
    orderStatus.textContent = '';
    setTimeout(syncDeliveryTime, 0);
});

function validateTime() {
    timeInput.setCustomValidity('');
    if (timeInput.disabled || !timeInput.value) return;
    const now = new Date();
    const [hours, minutes] = timeInput.value.split(':').map(Number);
    if (hours * 60 + minutes < now.getHours() * 60 + now.getMinutes()) {
        timeInput.setCustomValidity('Время доставки не должно быть раньше текущего времени.');
    }
}

orderForm.addEventListener('submit', async event => {
    event.preventDefault();
    if (!loaded || submitting) return;
    const error = getOrderError(selected);
    if (error) {
        showOrderNotification(error);
        return;
    }
    validateTime();
    if (!orderForm.reportValidity()) return;

    const form = new FormData(orderForm);
    const payload = {
        full_name: form.get('full_name').trim(),
        email: form.get('email').trim(),
        subscribe: form.has('subscribe') ? 1 : 0,
        phone: form.get('phone').trim(),
        delivery_address: form.get('delivery_address').trim(),
        delivery_type: form.get('delivery_type'),
        comment: form.get('comment')
    };
    if (payload.delivery_type === 'by_time') payload.delivery_time = form.get('delivery_time');
    for (const [category, field] of Object.entries(fieldNames)) {
        if (selected[category]) payload[field] = selected[category].id;
    }

    submitting = true;
    submitButton.disabled = true;
    orderForm.querySelector('[type="reset"]').disabled = true;
    orderCards.querySelectorAll('button').forEach(button => button.disabled = true);
    orderStatus.textContent = 'Отправка заказа…';
    try {
        const result = await apiRequest('/orders', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        });
        clearOrder();
        orderForm.reset();
        renderPage();
        orderStatus.textContent = `Учебный заказ №${result.id} успешно оформлен.`;
        showOrderNotification(`Заказ №${result.id} успешно оформлен!`);
    } catch (error) {
        orderStatus.textContent = '';
        showOrderNotification(`Не удалось оформить заказ: ${error.message}`);
    } finally {
        submitting = false;
        submitButton.disabled = false;
        orderForm.querySelector('[type="reset"]').disabled = false;
        orderCards.querySelectorAll('button').forEach(button => button.disabled = false);
    }
});

window.addEventListener('pageshow', event => {
    if (event.persisted && loaded && !submitting) {
        restoreOrder();
        renderPage();
    }
});
window.addEventListener('storage', event => {
    if ((event.key === STORAGE_KEY || event.key === null) && loaded && !submitting) {
        restoreOrder();
        renderPage();
    }
});
syncDeliveryTime();
