'use strict';

let dishes = [];

async function loadDishes() {
    const container = document.querySelector('.menu-section .dishes');
    const message = document.createElement('p');
    message.textContent = 'Загрузка блюд…';
    message.setAttribute('role', 'status');
    container.replaceChildren(message);

    try {
        const data = await apiRequest('/dishes');
        if (!Array.isArray(data) || !data.every(dish =>
            dish && Number.isInteger(dish.id) && dish.id > 0 &&
            typeof dish.keyword === 'string' && typeof dish.name === 'string' &&
            Number.isFinite(dish.price) && typeof dish.category === 'string' &&
            typeof dish.count === 'string' && typeof dish.image === 'string' &&
            typeof dish.kind === 'string'
        ) || new Set(data.map(dish => dish.id)).size !== data.length) {
            throw new Error('Некорректный формат данных о блюдах');
        }
        dishes = data;
        restoreOrder();
        renderPage();
    } catch (error) {
        console.error('Не удалось загрузить блюда:', error);
        message.textContent = 'Не удалось загрузить меню. Обновите страницу.';
        message.setAttribute('role', 'alert');
        container.replaceChildren(message);
    }
}

document.addEventListener('DOMContentLoaded', loadDishes);
