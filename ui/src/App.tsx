import { ChakraProvider, createSystem, defaultConfig } from '@chakra-ui/react';
import { Provider } from 'react-redux';
import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import { store } from './store/store';
import { MainLayout } from './components/layout/MainLayout';
import Dashboard from './pages/Dashboard';
import Layouts from './pages/Layouts';
import Trains from './pages/Trains';
import Cars from './pages/Cars';
import { Industries } from './pages/Industries';

const system = createSystem(defaultConfig);

function App() {
  return (
    <ChakraProvider value={system}>
      <Provider store={store}>
        <Router>
          <MainLayout>
            <Routes>
              <Route path="/" element={<Dashboard />} />
              <Route path="/layouts" element={<Layouts />} />
              <Route path="/trains" element={<Trains />} />
              <Route path="/cars" element={<Cars />} />
              <Route path="/industries" element={<Industries />} />
            </Routes>
          </MainLayout>
        </Router>
      </Provider>
    </ChakraProvider>
  );
}

export default App;
