'use strict';

const feedbackForm = document.querySelector('#feedback-form');
const feedbackStatus = document.querySelector('#feedback-status');
const feedbackButton = feedbackForm.querySelector('button[type="submit"]');

feedbackForm.addEventListener('submit', async event => {
    event.preventDefault();
    const data = Object.fromEntries(new FormData(feedbackForm));
    Object.keys(data).forEach(key => data[key] = data[key].trim());

    if (!data.name || !data.email || !data.message) {
        feedbackStatus.className = 'mt-3 mb-0 text-danger';
        feedbackStatus.textContent = 'Заполните все поля.';
        return;
    }

    feedbackButton.disabled = true;
    feedbackStatus.className = 'mt-3 mb-0 text-body-secondary';
    feedbackStatus.textContent = 'Отправка сообщения…';

    try {
        await apiRequest('/feedback', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        });
        feedbackForm.reset();
        feedbackStatus.className = 'mt-3 mb-0 text-success';
        feedbackStatus.textContent = 'Спасибо! Ваше сообщение сохранено.';
    } catch (error) {
        feedbackStatus.className = 'mt-3 mb-0 text-danger';
        feedbackStatus.textContent = 'Не удалось отправить сообщение. Убедитесь, что локальный сервер запущен, и попробуйте снова.';
    } finally {
        feedbackButton.disabled = false;
    }
});
