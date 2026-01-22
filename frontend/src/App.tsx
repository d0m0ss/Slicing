import { JobProvider } from './context/JobContext';
import { HomePage } from './pages/HomePage';

function App() {
  return (
    <JobProvider>
      <HomePage />
    </JobProvider>
  );
}

export default App;
