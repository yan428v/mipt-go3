const SETTINGS_SHEET = 'Настройки';
const TRANSACTIONS_SHEET = 'Транзакции';
const BUDGETS_SHEET = 'Бюджеты';
const REPORT_SHEET = 'Отчёт';

const STATUS_OK_PREFIX = 'OK';
const REPORT_FIRST_DATA_ROW = 5;
const REPORT_COLUMNS = 4;

function onOpen() {
  SpreadsheetApp.getUi()
    .createMenu('Финансы')
    .addItem('Создать листы', 'setupSheets')
    .addSeparator()
    .addItem('Отправить транзакции', 'sendTransactions')
    .addItem('Отправить бюджеты', 'sendBudgets')
    .addItem('Обновить отчёт', 'loadReport')
    .addToUi();
}

function setupSheets() {
  ensureSheet(SETTINGS_SHEET, [['API URL', ''], ['Логин', ''], ['Пароль', '']]);
  ensureSheet(TRANSACTIONS_SHEET, [['Дата', 'Сумма', 'Категория', 'Описание', 'Статус']]);
  ensureSheet(BUDGETS_SHEET, [['Категория', 'Лимит', 'Статус']]);
  ensureSheet(REPORT_SHEET, [
    ['С', ''],
    ['По', ''],
    ['', ''],
    ['Категория', 'Потрачено', 'Лимит бюджета', 'Использовано, %'],
  ]);
}

function sendTransactions() {
  const processed = sendRows(TRANSACTIONS_SHEET, 5, '/api/transactions', function (row) {
    return {
      date: toIsoDate(row[0]),
      amount: Number(row[1]),
      category: String(row[2]).trim(),
      description: String(row[3]).trim(),
    };
  }, function (body) {
    return STATUS_OK_PREFIX + ', id=' + body.id;
  });
  SpreadsheetApp.getActiveSpreadsheet().toast('Обработано строк: ' + processed, 'Транзакции');
}

function sendBudgets() {
  const processed = sendRows(BUDGETS_SHEET, 3, '/api/budgets', function (row) {
    return { category: String(row[0]).trim(), limit: Number(row[1]) };
  }, function () {
    return STATUS_OK_PREFIX;
  });
  SpreadsheetApp.getActiveSpreadsheet().toast('Обработано строк: ' + processed, 'Бюджеты');
}

function loadReport() {
  const settings = readSettings();
  const token = login(settings);
  const sheet = getSheet(REPORT_SHEET);
  const from = toIsoDate(sheet.getRange('B1').getValue());
  const to = toIsoDate(sheet.getRange('B2').getValue());

  const path = '/api/reports/summary?from=' + encodeURIComponent(from) + '&to=' + encodeURIComponent(to);
  const response = callApi(settings, token, 'get', path, null);
  if (response.status !== 200) {
    throw new Error('Отчёт не получен, HTTP ' + response.status + ': ' + response.body.error);
  }

  const lastRow = sheet.getLastRow();
  if (lastRow >= REPORT_FIRST_DATA_ROW) {
    sheet.getRange(REPORT_FIRST_DATA_ROW, 1, lastRow - REPORT_FIRST_DATA_ROW + 1, REPORT_COLUMNS).clearContent();
  }
  const rows = response.body.categories.map(function (category) {
    return [
      category.category,
      category.spent,
      category.budget_limit === null ? '' : category.budget_limit,
      category.budget_used_percent === null ? '' : category.budget_used_percent,
    ];
  });
  rows.push(['Итого', response.body.total, '', '']);
  sheet.getRange(REPORT_FIRST_DATA_ROW, 1, rows.length, REPORT_COLUMNS).setValues(rows);
}

function sendRows(sheetName, columnCount, path, buildPayload, buildOkStatus) {
  const settings = readSettings();
  const token = login(settings);
  const sheet = getSheet(sheetName);
  const lastRow = sheet.getLastRow();
  if (lastRow < 2) {
    return 0;
  }

  const rows = sheet.getRange(2, 1, lastRow - 1, columnCount).getValues();
  let processed = 0;
  rows.forEach(function (row, index) {
    const dataCells = row.slice(0, columnCount - 1);
    const isEmpty = dataCells.every(function (cell) { return cell === ''; });
    const isAlreadySent = String(row[columnCount - 1]).indexOf(STATUS_OK_PREFIX) === 0;
    if (isEmpty || isAlreadySent) {
      return;
    }
    const response = callApi(settings, token, 'post', path, buildPayload(row));
    const status = response.status === 201
      ? buildOkStatus(response.body)
      : 'Ошибка ' + response.status + ': ' + response.body.error;
    sheet.getRange(index + 2, columnCount).setValue(status);
    processed++;
  });
  return processed;
}

function readSettings() {
  const sheet = getSheet(SETTINGS_SHEET);
  const settings = {
    apiUrl: String(sheet.getRange('B1').getValue()).trim().replace(/\/+$/, ''),
    username: String(sheet.getRange('B2').getValue()).trim(),
    password: String(sheet.getRange('B3').getValue()),
  };
  if (!settings.apiUrl || !settings.username || !settings.password) {
    throw new Error('Заполните API URL, логин и пароль в ячейках B1:B3 листа «' + SETTINGS_SHEET + '»');
  }
  return settings;
}

function login(settings) {
  const response = callApi(settings, null, 'post', '/api/auth/login', {
    username: settings.username,
    password: settings.password,
  });
  if (response.status !== 200) {
    throw new Error('Не удалось войти, HTTP ' + response.status + ': ' + response.body.error);
  }
  return response.body.token;
}

function callApi(settings, token, method, path, payload) {
  const url = settings.apiUrl + path;
  const options = { method: method, muteHttpExceptions: true, headers: {} };
  if (token !== null) {
    options.headers.Authorization = 'Bearer ' + token;
  }
  if (payload !== null) {
    options.contentType = 'application/json';
    options.payload = JSON.stringify(payload);
  }

  const response = UrlFetchApp.fetch(url, options);
  const status = response.getResponseCode();
  const text = response.getContentText();
  try {
    return { status: status, body: JSON.parse(text) };
  } catch (parseError) {
    throw new Error('Ответ не в формате JSON, HTTP ' + status + ' от ' + url + ': ' + text.slice(0, 200));
  }
}

function getSheet(name) {
  const sheet = SpreadsheetApp.getActiveSpreadsheet().getSheetByName(name);
  if (sheet === null) {
    throw new Error('Нет листа «' + name + '». Выполните «Финансы → Создать листы»');
  }
  return sheet;
}

function ensureSheet(name, rows) {
  const spreadsheet = SpreadsheetApp.getActiveSpreadsheet();
  if (spreadsheet.getSheetByName(name) !== null) {
    return;
  }
  const sheet = spreadsheet.insertSheet(name);
  rows.forEach(function (row, index) {
    sheet.getRange(index + 1, 1, 1, row.length).setValues([row]);
  });
}

function toIsoDate(value) {
  if (Object.prototype.toString.call(value) === '[object Date]') {
    return Utilities.formatDate(value, SpreadsheetApp.getActiveSpreadsheet().getSpreadsheetTimeZone(), 'yyyy-MM-dd');
  }
  return String(value).trim();
}
