const API = '';

let currentUser = null;

function navigateTo(path) {
    window.history.pushState({}, '', path);
    render();
}

function getCurrentPath() {
    return window.location.pathname;
}

async function fetchJSON(url, options = {}) {
    const headers = {
        'Content-Type': 'application/json',
        ...options.headers
    };
    if (currentUser) {
        headers['X-User-Id'] = currentUser.id;
        headers['X-User-Role'] = currentUser.role;
    }
    const res = await fetch(API + url, { ...options, headers });
    if (!res.ok) {
        const text = await res.text();
        throw new Error(text || res.statusText);
    }
    // Если ответ пустой (204 No Content или 201 Created без тела)
    const contentLength = res.headers.get('content-length');
    if (res.status === 204 || (contentLength && contentLength === '0')) {
        return null;
    }
    // Пробуем прочитать тело
    const text = await res.text();
    if (!text) return null;
    try {
        return JSON.parse(text);
    } catch (e) {
        console.warn('Failed to parse JSON, response text:', text);
        return null; // Не выбрасываем ошибку, а возвращаем null
    }
}

async function loadUsers() {
    return fetchJSON('/users');
}

async function getMeetings() {
    return fetchJSON('/meetings');
}

async function createMeeting(meeting) {
    return fetchJSON('/meetings', { method: 'POST', body: JSON.stringify(meeting) });
}

async function updateMeeting(id, meeting) {
    return fetchJSON(`/meetings/${id}`, { method: 'PUT', body: JSON.stringify(meeting) });
}

async function getMeeting(id) {
    return fetchJSON(`/meetings/${id}`);
}

async function getTopics(meetingId, statusFilter = '', search = '') {
    let url = `/topics?meeting_id=${meetingId}`;
    if (statusFilter) url += `&status=${statusFilter}`;
    if (search) url += `&search=${encodeURIComponent(search)}`;
    return fetchJSON(url);
}

async function addTopic(topic) {
    return fetchJSON('/topics/add', { method: 'POST', body: JSON.stringify(topic) });
}

async function approveTopic(id) {
    return fetchJSON(`/topics/approve?id=${id}`, { method: 'POST' });
}

async function rejectTopic(id) {
    return fetchJSON(`/topics/reject?id=${id}`, { method: 'POST' });
}

async function updateTopicOrder(id, orderNo) {
    return fetchJSON(`/topics/update?id=${id}&order_no=${orderNo}`, { method: 'PUT' });
}

async function deleteTopic(id) {
    return fetchJSON(`/topics/delete?id=${id}`, { method: 'DELETE' });
}

function LoginPage() {
    const [users, setUsers] = React.useState([]);
    const [loading, setLoading] = React.useState(true);
    const [error, setError] = React.useState('');

    React.useEffect(() => {
        loadUsers().then(setUsers).catch(e => setError(e.message)).finally(() => setLoading(false));
    }, []);

    if (loading) return React.createElement('div', { className: 'loading' }, 'Загрузка пользователей...');
    if (error) return React.createElement('div', { className: 'error' }, 'Ошибка: ' + error);

    return React.createElement('div', { className: 'container' },
        React.createElement('h1', null, 'Выберите пользователя'),
        React.createElement('ul', null,
            users.map(user => React.createElement('li', { key: user.id },
                React.createElement('button', {
                    onClick: () => {
                        localStorage.setItem('user_id', user.id);
                        localStorage.setItem('user_role', user.role);
                        currentUser = { id: user.id, name: user.name, role: user.role };
                        navigateTo('/meetings');
                    }
                }, `${user.name} (${user.role})`)
            ))
        )
    );
}

function MeetingsPage() {
    const [meetings, setMeetings] = React.useState([]);
    const [loading, setLoading] = React.useState(true);
    const [error, setError] = React.useState('');
    const [showCreateForm, setShowCreateForm] = React.useState(false);
    const [newTitle, setNewTitle] = React.useState('');
    const [newDateTime, setNewDateTime] = React.useState('');
    const [statusFilter, setStatusFilter] = React.useState('all');
    const [dateFromFilter, setDateFromFilter] = React.useState('');

    const loadMeetings = async () => {
        setLoading(true);
        try {
            let data = await getMeetings();
            if (!data) data = [];
            if (statusFilter !== 'all') {
                data = data.filter(m => m.status === statusFilter);
            }
            if (dateFromFilter) {
                const fromDate = new Date(dateFromFilter);
                data = data.filter(m => new Date(m.date_time) >= fromDate);
            }
            setMeetings(data);
        } catch (e) {
            setError(e.message);
            setMeetings([]);
        } finally {
            setLoading(false);
        }
    };

    React.useEffect(() => {
        if (!currentUser) return;
        loadMeetings();
    }, [statusFilter, dateFromFilter]);

    const handleCreate = async () => {
        if (!newTitle) return alert('Введите название');
        if (!newDateTime) return alert('Выберите дату и время');
        const date = new Date(newDateTime);
        if (isNaN(date.getTime())) return alert('Введите корректную дату');
        if (date < new Date()) return alert('Дата не может быть в прошлом');
        // Преобразуем "2026-03-31T00:00" в "2026-03-31T00:00:00Z"
        const formattedDateTime = newDateTime + ':00Z';
        try {
            await createMeeting({ title: newTitle, date_time: formattedDateTime, created_by: currentUser.id });
            setNewTitle('');
            setNewDateTime('');
            setShowCreateForm(false);
            loadMeetings();
        } catch (e) {
            alert('Ошибка: ' + e.message);
        }
    };

    const completeMeeting = async (id) => {
        const meeting = meetings.find(m => m.id === id);
        if (!meeting) return;
        if (meeting.status === 'completed') return alert('Встреча уже завершена');
        try {
            await updateMeeting(id, { ...meeting, status: 'completed' });
            loadMeetings();
        } catch (e) {
            alert('Ошибка: ' + e.message);
        }
    };

    const openMeeting = (id) => {
        navigateTo(`/meetings/${id}`);
    };

    if (!currentUser) return null;

    return React.createElement('div', { className: 'container' },
        React.createElement('nav', null,
            React.createElement('a', { href: '#', onClick: (e) => { e.preventDefault(); navigateTo('/meetings'); } }, 'Встречи'),
            React.createElement('span', null, ` | Пользователь: ${currentUser.name} (${currentUser.role})`),
            React.createElement('button', { onClick: () => { localStorage.clear(); currentUser = null; navigateTo('/login'); } }, 'Выйти')
        ),
        React.createElement('h1', null, 'Список встреч'),
        React.createElement('div', null,
            React.createElement('label', null, 'Фильтр по статусу: '),
            React.createElement('select', { value: statusFilter, onChange: e => setStatusFilter(e.target.value) },
                React.createElement('option', { value: 'all' }, 'Все'),
                React.createElement('option', { value: 'planned' }, 'Запланированные'),
                React.createElement('option', { value: 'completed' }, 'Завершённые')
            ),
            React.createElement('label', null, ' Дата от: '),
            React.createElement('input', { type: 'date', value: dateFromFilter, onChange: e => setDateFromFilter(e.target.value) })
        ),
        currentUser.role === 'admin' && !showCreateForm && React.createElement('button', { onClick: () => setShowCreateForm(true) }, '+ Создать встречу'),
        showCreateForm && React.createElement('div', { style: { margin: '10px 0', padding: '10px', border: '1px solid #ccc' } },
            React.createElement('input', { type: 'text', placeholder: 'Название', value: newTitle, onChange: e => setNewTitle(e.target.value) }),
            React.createElement('input', { type: 'datetime-local', value: newDateTime, onChange: e => setNewDateTime(e.target.value) }),
            React.createElement('button', { onClick: handleCreate }, 'Сохранить'),
            React.createElement('button', { onClick: () => setShowCreateForm(false) }, 'Отмена')
        ),
        loading && React.createElement('div', { className: 'loading' }, 'Загрузка...'),
        error && React.createElement('div', { className: 'error' }, error),
        !loading && !error && meetings.length === 0 && React.createElement('div', null, 'Нет встреч'),
        !loading && !error && meetings.map(m => React.createElement('div', { key: m.id, className: 'meeting-card' },
            React.createElement('h3', null, m.title),
            React.createElement('p', null, 'Дата: ', new Date(m.date_time).toLocaleString()),
            React.createElement('p', null, 'Статус: ', m.status),
            React.createElement('button', { onClick: () => openMeeting(m.id) }, 'Открыть'),
            currentUser.role === 'admin' && m.status !== 'completed' && React.createElement('button', { className: 'success', onClick: () => completeMeeting(m.id) }, 'Завершить встречу')
        ))
    );
}

function MeetingPage({ id }) {
    const [meeting, setMeeting] = React.useState(null);
    const [topics, setTopics] = React.useState([]);
    const [loading, setLoading] = React.useState(true);
    const [error, setError] = React.useState('');
    const [newTitle, setNewTitle] = React.useState('');
    const [newDesc, setNewDesc] = React.useState('');
    const [statusFilter, setStatusFilter] = React.useState('all');
    const [search, setSearch] = React.useState('');

    const loadData = async () => {
        setLoading(true);
        try {
            const meetingData = await getMeeting(id);
            setMeeting(meetingData);
            let topicsData = await getTopics(id, statusFilter !== 'all' ? statusFilter : '', search);
            if (!topicsData) topicsData = [];
            setTopics(topicsData);
        } catch (e) {
            setError(e.message);
            setTopics([]);
        } finally {
            setLoading(false);
        }
    };

    React.useEffect(() => {
        if (!currentUser) return;
        loadData();
    }, [id, statusFilter, search]);

    const addTopicHandler = async () => {
        if (!newTitle) return alert('Введите заголовок');
        try {
            await addTopic({ title: newTitle, description: newDesc, meeting_id: parseInt(id), author_id: currentUser.id });
            setNewTitle('');
            setNewDesc('');
            loadData();
        } catch (e) {
            alert('Ошибка: ' + e.message);
        }
    };

    const approve = async (topicId) => {
        try {
            await approveTopic(topicId);
            loadData();
        } catch (e) { alert(e.message); }
    };
    const reject = async (topicId) => {
        try {
            await rejectTopic(topicId);
            loadData();
        } catch (e) { alert(e.message); }
    };
    const del = async (topicId) => {
        if (!confirm('Удалить тему?')) return;
        try {
            await deleteTopic(topicId);
            loadData();
        } catch (e) { alert(e.message); }
    };
    const moveUp = async (topic, index) => {
        if (index === 0) return;
        const newOrder = topics[index - 1].order_no;
        await updateTopicOrder(topic.id, newOrder);
        await updateTopicOrder(topics[index - 1].id, topic.order_no);
        loadData();
    };
    const moveDown = async (topic, index) => {
        if (index === topics.length - 1) return;
        const newOrder = topics[index + 1].order_no;
        await updateTopicOrder(topic.id, newOrder);
        await updateTopicOrder(topics[index + 1].id, topic.order_no);
        loadData();
    };

    if (!currentUser) return null;
    if (loading) return React.createElement('div', { className: 'container loading' }, 'Загрузка...');
    if (error) return React.createElement('div', { className: 'container error' }, 'Ошибка: ' + error);
    if (!meeting) return React.createElement('div', { className: 'container' }, 'Встреча не найдена');

    return React.createElement('div', { className: 'container' },
        React.createElement('nav', null,
            React.createElement('a', { href: '#', onClick: (e) => { e.preventDefault(); navigateTo('/meetings'); } }, '← Назад к встречам'),
            React.createElement('span', null, ` | Пользователь: ${currentUser.name} (${currentUser.role})`)
        ),
        React.createElement('h1', null, meeting.title),
        React.createElement('p', null, 'Дата: ', new Date(meeting.date_time).toLocaleString()),
        React.createElement('p', null, 'Статус: ', meeting.status),
        React.createElement('hr', null),
        React.createElement('h2', null, 'Темы повестки'),
        React.createElement('div', null,
            React.createElement('label', null, 'Фильтр по статусу: '),
            React.createElement('select', { value: statusFilter, onChange: e => setStatusFilter(e.target.value) },
                React.createElement('option', { value: 'all' }, 'Все'),
                React.createElement('option', { value: 'pending' }, 'На рассмотрении'),
                React.createElement('option', { value: 'approved' }, 'Утверждено'),
                React.createElement('option', { value: 'rejected' }, 'Отклонено')
            ),
            React.createElement('label', null, ' Поиск: '),
            React.createElement('input', { type: 'text', placeholder: 'Заголовок', value: search, onChange: e => setSearch(e.target.value) })
        ),
        React.createElement('h3', null, 'Добавить тему'),
        React.createElement('div', null,
            React.createElement('input', { type: 'text', placeholder: 'Заголовок', value: newTitle, onChange: e => setNewTitle(e.target.value) }),
            React.createElement('input', { type: 'text', placeholder: 'Описание', value: newDesc, onChange: e => setNewDesc(e.target.value) }),
            React.createElement('button', { onClick: addTopicHandler }, 'Добавить')
        ),
        React.createElement('table', null,
            React.createElement('thead', null,
                React.createElement('tr', null,
                    React.createElement('th', null, 'Порядок'),
                    React.createElement('th', null, 'Статус'),
                    React.createElement('th', null, 'Заголовок'),
                    React.createElement('th', null, 'Описание'),
                    React.createElement('th', null, 'Действия')
                )
            ),
            React.createElement('tbody', null,
                topics.map((t, idx) => React.createElement('tr', { key: t.id },
                    React.createElement('td', null,
                        currentUser.role === 'admin' && React.createElement('button', { onClick: () => moveUp(t, idx) }, '↑'),
                        currentUser.role === 'admin' && React.createElement('button', { onClick: () => moveDown(t, idx) }, '↓'),
                        React.createElement('span', null, t.order_no)
                    ),
                    React.createElement('td', null, t.status),
                    React.createElement('td', null, t.title),
                    React.createElement('td', null, t.description),
                    React.createElement('td', null,
                        currentUser.role === 'admin' && t.status !== 'approved' && React.createElement('button', { className: 'success', onClick: () => approve(t.id) }, 'Approve'),
                        currentUser.role === 'admin' && t.status !== 'rejected' && React.createElement('button', { className: 'danger', onClick: () => reject(t.id) }, 'Reject'),
                        (currentUser.role === 'admin' || (currentUser.id === t.author_id && t.status === 'pending')) &&
                        React.createElement('button', { className: 'danger', onClick: () => del(t.id) }, 'Delete')
                    )
                ))
            )
        ),
        topics.length === 0 && React.createElement('div', null, 'Нет тем')
    );
}

function App() {
    const [initialized, setInitialized] = React.useState(false);
    React.useEffect(() => {
        const userId = localStorage.getItem('user_id');
        const userRole = localStorage.getItem('user_role');
        if (userId && userRole) {
            currentUser = { id: parseInt(userId), role: userRole, name: '' };
        }
        setInitialized(true);
        const onPop = () => render();
        window.addEventListener('popstate', onPop);
        return () => window.removeEventListener('popstate', onPop);
    }, []);

    if (!initialized) return React.createElement('div', null, 'Загрузка...');

    const path = getCurrentPath();
    if (path === '/login' || (!currentUser && path !== '/login')) {
        if (currentUser) navigateTo('/meetings');
        return React.createElement(LoginPage);
    }
    if (path === '/meetings') {
        return React.createElement(MeetingsPage);
    }
    const match = path.match(/^\/meetings\/(\d+)$/);
    if (match) {
        const id = match[1];
        return React.createElement(MeetingPage, { id });
    }
    navigateTo('/meetings');
    return null;
}

let rootInstance = null;
function render() {
    const container = document.getElementById('app');
    if (!container) return;
    if (!rootInstance) {
        if (ReactDOM.createRoot) {
            rootInstance = ReactDOM.createRoot(container);
        } else {
            ReactDOM.render(React.createElement(App), container);
            return;
        }
    }
    rootInstance.render(React.createElement(App));
}

render();