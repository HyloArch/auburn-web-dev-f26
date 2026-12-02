import { useState } from "react";
import "./App.css";
import ProjectCard from "./components/project-card";
import ProjectForm from "./components/project-form";
import { useEffect } from "react";

function App() {
  const [projects, setProjects] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  const [showProjectForm, setShowProjectForm] = useState(false);

  const addProject = (project) => {
    fetch("api/projects", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify(project),
    })
      .then((res) => {
        if (!res.ok) {
          throw new Error(`HTTP error! Status: ${res.status}`);
        }

        return res.json();
      })
      .then((data) => {
        console.log("Success:", data);
        setProjects([...projects, data]);
      })
      .catch((error) => {
        console.error("Error during POST request:", error);
      });
  };

  const loadTasks = async () => {
    fetch("api/projects")
      .then((res) => res.json())
      .then((data) => {
        console.log(data);

        setProjects(data);
      })
      .catch(() => {
        setError("Failed to load projects.");
      })
      .finally(() => {
        setLoading(false);
      });
  };

  useEffect(() => {
    loadTasks();
  }, []);

  return (
    <>
      <h1>ProjectHub</h1>
      <h2>My Projects</h2>
      <div className="projects">
        {loading ? (
          <p>Loading projects...</p>
        ) : error ? (
          <p>Error: {error}</p>
        ) : (
          projects.map((project, index) => (
            <ProjectCard key={index} project={project} />
          ))
        )}
      </div>
      {!showProjectForm ? (
        <button onClick={() => setShowProjectForm(true)}>
          Create New Project
        </button>
      ) : (
        <ProjectForm
          onSubmit={addProject}
          close={() => setShowProjectForm(false)}
        />
      )}
    </>
  );
}

export default App;
