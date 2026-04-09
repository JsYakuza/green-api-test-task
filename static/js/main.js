async function sendToProxy(methodName, extraData = {}) {
    const responseField = document.getElementById('response');
    responseField.value = "Загрузка...";

    const payload = {
        ...getBaseData(),
        ...extraData,
        methodName: methodName,
    };

    try {
        const res = await fetch('/api/proxy', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        });
        const data = await res.json();
        responseField.value = JSON.stringify(data, null, 4);
    } catch (e) {
        responseField.value = "Ошибка: " + e.message;
    }
}

function getBaseData() {
    return {
        idInstance: document.getElementById('idInstance').value,
        apiTokenInstance: document.getElementById('apiTokenInstance').value
    };
}

async function getSettings() {
    await sendToProxy('getSettings');
}

async function getStateInstance() {
    await sendToProxy('getStateInstance');
}

async function sendMessage() {
    const data = {
        chatId: document.getElementById('chatId').value,
        message: document.getElementById('message').value
    };
    await sendToProxy('sendMessage', data);
}

async function sendFileByUrl() {
    const data = {
        chatId: document.getElementById('chatIdFile').value,
        fileUrl: document.getElementById('fileUrl').value
    };
    await sendToProxy('sendFileByUrl', data);
}
