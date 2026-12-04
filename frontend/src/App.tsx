import { Navigate } from "react-router-dom";
import { CurrentUserRole } from "./api/models";
import { useAuthContext } from "./contexts/use-auth-context";

// send each role to their dashboard
function App() {
  const { role } = useAuthContext();

  if (role === CurrentUserRole.counselor) {
    return <Navigate to="/counselor" replace />;
  }
  if (role === CurrentUserRole.student) {
    return <Navigate to="/student-tasks" replace />;
  }
  
  return null;
}

export default App;
