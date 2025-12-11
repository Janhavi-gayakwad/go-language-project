const chatBox = document.getElementById('chat-box');
const userInput = document.getElementById('user-input');
const sendBtn = document.getElementById('send-btn');

function appendMessage(text, className) {
  const msg = document.createElement('div');
  msg.className = className;
  msg.textContent = text;
  chatBox.appendChild(msg);
  chatBox.scrollTop = chatBox.scrollHeight;
}

function addTypingIndicator() {
  const typing = document.createElement('div');
  typing.className = 'bot-msg typing';
  
  // Make the text bold and larger
  typing.innerHTML = '<strong style="font-size: 50px;">...</strong>';
  
  typing.id = 'typing';
  chatBox.appendChild(typing);
  chatBox.scrollTop = chatBox.scrollHeight;
}


function removeTypingIndicator() {
  const typing = document.getElementById('typing');
  if (typing) typing.remove();
}

sendBtn.addEventListener('click', sendMessage);
userInput.addEventListener('keydown', e => {
  if (e.key === 'Enter') sendMessage();
});

function sendMessage() {
  const text = userInput.value.trim();
  if (!text) return;

  appendMessage(text, 'user-msg');
  userInput.value = '';

  addTypingIndicator();

  fetch('/chat', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ content: text })
  })
    .then(res => res.json())
    .then(data => {
      removeTypingIndicator();
      appendMessage(data.response, 'bot-msg');
    })
    .catch(() => {
      removeTypingIndicator();
      appendMessage('Something went wrong.', 'bot-msg');
    });
}
