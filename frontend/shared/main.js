import { strToOptions } from '@yimoka/shared';

const tags = document.querySelector('#tags');
const select = document.querySelector('#options');

function renderOptions() {
  const options = strToOptions(tags.value);
  select.replaceChildren(...options.map(({ label, value }) => new Option(label, value)));
  select.disabled = options.length === 0;
}

tags.addEventListener('input', renderOptions);
renderOptions();
