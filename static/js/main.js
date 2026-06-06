function switchTab(event, tabId) {
    var headers = document.querySelectorAll('.tab-header');
    headers.forEach(function(h) { h.classList.remove('active'); });
    event.target.classList.add('active');

    var contents = document.querySelectorAll('.tab-content');
    contents.forEach(function(c) { c.classList.remove('active'); });
    document.getElementById(tabId).classList.add('active');
}

document.addEventListener('DOMContentLoaded', function() {
    var deleteForms = document.querySelectorAll('form[onsubmit]');
    deleteForms.forEach(function(form) {
        form.addEventListener('submit', function(e) {
            if (!confirm('确认删除？此操作不可恢复。')) {
                e.preventDefault();
            }
        });
    });
});
