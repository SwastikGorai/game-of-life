import './styles.css';
import { bootstrap } from './app';

const root = document.querySelector('#app');
if (!(root instanceof HTMLElement)) {
  throw new Error('Missing #app root element');
}

bootstrap(root).catch((err) => {
  console.error(err);
});
