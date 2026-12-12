'use strict';

const cardTemplate = document.querySelector('#dish-template');

function createDishCard(dish, remove = false) {
    const fragment = cardTemplate.content.cloneNode(true);
    const card = fragment.querySelector('.dish');
    card.dataset.dish = dish.id;
    card.dataset.kind = dish.kind;
    const image = card.querySelector('.dish-image');
    image.src = dish.image;
    image.alt = dish.name;
    card.querySelector('.dish-price').textContent = `${dish.price} ₽`;
    card.querySelector('.dish-name').textContent = dish.name;
    card.querySelector('.dish-weight').textContent = dish.count;
    const button = card.querySelector('button');
    if (remove) {
        button.textContent = 'Удалить';
        button.removeAttribute('aria-pressed');
    } else {
        const isSelected = selected[dish.category]?.id === dish.id;
        card.classList.toggle('is-selected', isSelected);
        button.setAttribute('aria-pressed', String(isSelected));
    }
    return fragment;
}

function renderMenu() {
    document.querySelectorAll('.menu-section[data-category]').forEach(section => {
        const category = section.dataset.category;
        const container = section.querySelector('.dishes');
        const categoryDishes = dishes.filter(dish => dish.category === category)
            .sort((a, b) => a.name.localeCompare(b.name, 'ru'));
        container.replaceChildren();
        categoryDishes.forEach(dish => container.append(createDishCard(dish)));
        updateSectionFilter(section);
    });
}
